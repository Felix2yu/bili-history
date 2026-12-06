package database

import (
	"database/sql"
	"fmt"
	"sort"
	"strings"

	"bilibili-history-go/internal/models"
	"bilibili-history-go/internal/utils"
)

// maxWatchSyncRows is the hard ceiling on one aggregate read. The production
// archive has tens of thousands of distinct bvids, so the old 10k cap silently
// truncated a full sync; the ceiling now covers that scale while still bounding
// one response.
const maxWatchSyncRows = 100000

// BatchGetWatchProgress returns the most recent viewing state for each requested
// bvid. A row in any year table counts as watched; progress == -1 marks a
// completed play and is normalized to the recorded duration.
func BatchGetWatchProgress(bvids []string) (map[string]models.WatchProgress, error) {
	result := make(map[string]models.WatchProgress, len(bvids))
	if len(bvids) == 0 {
		return result, nil
	}

	db := GetSQLiteDB()
	conn := db.GetDB()
	if conn == nil {
		return nil, fmt.Errorf("database not initialized")
	}
	years, err := db.GetAvailableYears()
	if err != nil {
		return nil, err
	}

	placeholders := make([]string, len(bvids))
	args := make([]interface{}, len(bvids))
	for i, bvid := range bvids {
		placeholders[i] = "?"
		args[i] = bvid
	}
	inClause := strings.Join(placeholders, ",")

	for _, year := range years {
		tableName := fmt.Sprintf("bilibili_history_%d", year)
		exists, _ := db.TableExists(tableName)
		if !exists {
			continue
		}
		rows, err := conn.Query(fmt.Sprintf(`
			SELECT bvid, progress, duration, view_at FROM %s
			WHERE bvid IN (%s) AND COALESCE(business, '') NOT IN ('live', 'article', 'article-list')
			ORDER BY view_at DESC, id DESC
		`, tableName, inClause), args...)
		if err != nil {
			continue
		}
		for rows.Next() {
			var bvid string
			var progress, duration int
			var viewAt int64
			if rows.Scan(&bvid, &progress, &duration, &viewAt) != nil {
				continue
			}
			if _, seen := result[bvid]; seen {
				continue // first row is the newest across all year tables
			}
			finished := progress == -1 || (duration > 0 && progress >= duration)
			if progress < 0 {
				progress = duration
			}
			result[bvid] = models.WatchProgress{
				Bvid: bvid, Watched: true, Progress: progress, Duration: duration,
				Finished: finished, ViewAt: viewAt,
			}
		}
		rows.Close()
	}
	return result, nil
}

// WatchSyncPage returns the newest state per bvid across every year table.
// Since > 0 restricts the scan to rows at or after that view_at so a client
// with a cached baseline only fetches the delta. Limit caps the number of rows
// scanned per call; Next reports the view_at to resume from when more remain.
// Only the four fields a cover needs are read, keeping a full sync to one
// request instead of hundreds of archive pages.
func WatchSyncPage(since int64, limit int) (*models.WatchSyncPage, error) {
	db := GetSQLiteDB()
	conn := db.GetDB()
	if conn == nil {
		return nil, fmt.Errorf("database not initialized")
	}
	if limit <= 0 || limit > maxWatchSyncRows {
		limit = maxWatchSyncRows
	}
	page := &models.WatchSyncPage{Records: []models.WatchProgress{}}
	states := make(map[string]models.WatchProgress)

	years, err := db.GetAvailableYears()
	if err != nil {
		return nil, err
	}
	for _, year := range years {
		tableName := fmt.Sprintf("bilibili_history_%d", year)
		exists, _ := db.TableExists(tableName)
		if !exists {
			continue
		}
		rows, err := conn.Query(fmt.Sprintf(`
			SELECT bvid, progress, duration, view_at FROM %s
			WHERE bvid != '' AND view_at >= ? AND %s
			ORDER BY view_at DESC, id DESC`, tableName, excludedBusinessSQL()), since)
		if err != nil {
			continue
		}
		for rows.Next() {
			var bvid string
			var progress, duration int
			var viewAt int64
			if rows.Scan(&bvid, &progress, &duration, &viewAt) != nil {
				continue
			}
			// Newest row wins; the query is ordered per table and only rows at or
			// after `since` are considered, so cross-table comparison by view_at
			// yields the latest state overall.
			if prior, ok := states[bvid]; ok && prior.ViewAt >= viewAt {
				continue
			}
			finished := progress == -1 || (duration > 0 && progress >= duration)
			if progress < 0 {
				progress = duration
			}
			states[bvid] = models.WatchProgress{
				Bvid: bvid, Watched: true, Progress: progress, Duration: duration,
				Finished: finished, ViewAt: viewAt,
			}
			if len(states) >= limit {
				break
			}
		}
		rows.Close()
		if len(states) >= limit {
			break
		}
	}

	// Emit in newest-first order so the client's greedy merge sees fresh rows first.
	list := make([]models.WatchProgress, 0, len(states))
	for _, record := range states {
		list = append(list, record)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ViewAt > list[j].ViewAt })
	page.Records = list
	for _, record := range list {
		if record.ViewAt > page.ServerAt {
			page.ServerAt = record.ViewAt
		}
	}
	// A full scan (since == 0) has no resumable cursor: every row was read. An
	// incremental call resumes just after the oldest view_at in this page only
	// when the cap truncated results; otherwise there is nothing left.
	if since > 0 && len(list) >= limit && len(list) > 0 {
		page.Next = list[len(list)-1].ViewAt
		page.HasMore = true
	}
	return page, nil
}

// UpsertWatchProgress writes one external playback report into the year table
// matching its timestamp, reusing the same 24 h session merge as Bilibili sync.
func UpsertWatchProgress(record *models.HistoryRecord) error {
	db := GetSQLiteDB()
	conn := db.GetDB()
	if conn == nil {
		return fmt.Errorf("database not initialized")
	}
	year := utils.GetYearFromTimestamp(record.ViewAt)
	if err := db.EnsureTableForYear(year); err != nil {
		return err
	}
	tableName := fmt.Sprintf("bilibili_history_%d", year)

	// Two reports can land in the same second. InsertHistoryRecord only moves a
	// row forward when view_at is strictly newer, so handle an existing row here
	// and allow an equal timestamp to replace the progress.
	var existingID int64
	var existingViewAt int64
	err := conn.QueryRow(fmt.Sprintf(
		"SELECT id, view_at FROM %s WHERE bvid = ? ORDER BY view_at DESC LIMIT 1", tableName),
		record.Bvid).Scan(&existingID, &existingViewAt)
	if err == nil {
		// Device clocks differ by a few minutes. Reject only a clearly stale report, and never
		// rewind view_at even when the progress itself is newer and should still be stored.
		if record.ViewAt < existingViewAt-24*3600 {
			return nil
		}
		_, err = conn.Exec(fmt.Sprintf(
			`UPDATE %s SET view_at = MAX(view_at, ?), progress = ?, current = ?, duration = ?,
			cover = CASE WHEN ? = '' THEN cover ELSE ? END WHERE id = ?`,
			tableName), record.ViewAt, record.Progress, record.Current, record.Duration,
			record.Cover, record.Cover, existingID)
		return err
	}
	if err != sql.ErrNoRows {
		return err
	}
	_, err = InsertHistoryRecord(conn, tableName, record)
	return err
}
