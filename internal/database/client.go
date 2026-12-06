package database

import (
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"time"

	"bilibili-history-go/internal/models"
)

// This file backs the external client channel (/api/client/*). The queries read
// the same per-year history tables and mirror databases the web UI uses; nothing
// here writes, so a client can never corrupt the archive.

// clientVideoColumns is the projection every client list uses, in scan order.
const clientVideoColumns = `bvid, COALESCE(NULLIF(title, ''), long_title, ''), COALESCE(cover, ''),
	COALESCE(author_name, ''), COALESCE(author_mid, 0), COALESCE(duration, 0),
	COALESCE(progress, 0), view_at, COALESCE(business, ''),
	COALESCE(main_category, ''), COALESCE(tag_name, '')`

// clientVideoDedupeInner is the projection used inside the archive dedupe
// subquery. Each expression gets an explicit alias so the outer SELECT can
// reference it; clientVideoColumns itself refers to raw columns (long_title)
// that do not survive the subquery.
const clientVideoDedupeInner = `bvid AS bvid,
	COALESCE(NULLIF(title, ''), long_title, '') AS title, COALESCE(cover, '') AS cover,
	COALESCE(author_name, '') AS author_name, COALESCE(author_mid, 0) AS author_mid,
	COALESCE(duration, 0) AS duration, COALESCE(progress, 0) AS progress,
	view_at AS view_at, COALESCE(business, '') AS business,
	COALESCE(main_category, '') AS main_category, COALESCE(tag_name, '') AS tag_name`

const clientVideoDedupeOuter = `bvid, title, cover, author_name, author_mid,
	duration, progress, view_at, business, main_category, tag_name`

// excludedBusinesses never carry a playable position: a live room has no fixed
// duration and an article has no player, so a 继续观看 queue must skip them.
var excludedBusinesses = []string{"live", "article", "article-list"}

func excludedBusinessSQL() string {
	quoted := make([]string, len(excludedBusinesses))
	for i, value := range excludedBusinesses {
		quoted[i] = "'" + value + "'"
	}
	return "COALESCE(business, '') NOT IN (" + strings.Join(quoted, ",") + ")"
}

// scanClientVideos reads rows produced by clientVideoColumns.
func scanClientVideos(rows *sql.Rows) ([]models.ClientVideo, error) {
	defer rows.Close()
	var result []models.ClientVideo
	for rows.Next() {
		var item models.ClientVideo
		if err := rows.Scan(&item.Bvid, &item.Title, &item.Cover, &item.Author, &item.AuthorMid,
			&item.Duration, &item.Progress, &item.ViewAt, &item.Business,
			&item.MainCategory, &item.SubCategory); err != nil {
			continue
		}
		if item.Bvid == "" {
			continue
		}
		// A finished play is stored as -1 by Bilibili's own sync; normalize it so
		// the client only ever sees a position inside the video.
		item.Finished = item.Progress < 0 || (item.Duration > 0 && item.Progress >= item.Duration)
		if item.Progress < 0 {
			item.Progress = item.Duration
		}
		if item.Progress < 0 {
			item.Progress = 0
		}
		result = append(result, item)
	}
	return result, nil
}

// yearTables returns the existing history tables, newest year first.
func yearTables() ([]string, error) {
	db := GetSQLiteDB()
	if db == nil || db.GetDB() == nil {
		return nil, fmt.Errorf("database not initialized")
	}
	years, err := db.GetAvailableYears()
	if err != nil {
		return nil, err
	}
	// GetAvailableYears orders by table name DESC, which is only correct while
	// every year has four digits; sort explicitly so a five-digit year cannot
	// slip in between.
	sort.Sort(sort.Reverse(sort.IntSlice(years)))
	tables := make([]string, 0, len(years))
	for _, year := range years {
		name := fmt.Sprintf("bilibili_history_%d", year)
		if exists, _ := db.TableExists(name); exists {
			tables = append(tables, name)
		}
	}
	return tables, nil
}

// RecentWatch returns the videos the user started but has not finished, newest
// first. One entry per bvid: bili-history writes a row per viewing session, and
// the queue should offer the video once, at its latest position.
func RecentWatch(limit int) ([]models.ClientVideo, error) {
	if limit <= 0 {
		limit = 30
	}
	if limit > 100 {
		limit = 100
	}
	tables, err := yearTables()
	if err != nil {
		return nil, err
	}

	seen := make(map[string]bool, limit)
	var merged []models.ClientVideo
	for _, table := range tables {
		// Read more than needed per year table: after de-duplication across years
		// and after dropping finished rows, the newest `limit` entries are almost
		// always inside this window, and a too-small window would under-fill.
		query := fmt.Sprintf(`SELECT %s FROM %s
			WHERE progress > 0 AND bvid != '' AND %s
			  AND NOT (progress = -1 OR (duration > 0 AND progress >= duration))
			ORDER BY view_at DESC, bvid ASC LIMIT ?`, clientVideoColumns, table, excludedBusinessSQL())
		rows, err := GetSQLiteDB().GetDB().Query(query, limit*3)
		if err != nil {
			continue
		}
		items, err := scanClientVideos(rows)
		if err != nil {
			continue
		}
		for _, item := range items {
			if seen[item.Bvid] || item.Finished {
				continue
			}
			seen[item.Bvid] = true
			merged = append(merged, item)
		}
	}
	sort.SliceStable(merged, func(i, j int) bool {
		if merged[i].ViewAt != merged[j].ViewAt {
			return merged[i].ViewAt > merged[j].ViewAt
		}
		return merged[i].Bvid < merged[j].Bvid
	})
	if len(merged) > limit {
		merged = merged[:limit]
	}
	if merged == nil {
		merged = []models.ClientVideo{}
	}
	return merged, nil
}

// ArchiveHistoryParams describes one cursor page of the archive.
type ArchiveHistoryParams struct {
	// Cursor is the view_at to continue after; 0 starts at the newest row.
	Cursor int64
	// CursorBvid disambiguates rows sharing the same view_at second. With it set,
	// the page continues strictly after (Cursor, CursorBvid) in newest-first order.
	CursorBvid string
	// Dedupe keeps only the newest row per bvid instead of every viewing session.
	Dedupe  bool
	Limit   int
	Keyword string
	// Business limits the list to one kind ("video", "live", …); empty means all.
	Business string
	// Year limits the query to one history table; 0 scans every year.
	Year int
	// MainCategory and SubCategory match the web archive's partition fields.
	MainCategory string
	SubCategory  string
	// Duration bounds are inclusive seconds; zero means no bound.
	MinDuration int
	MaxDuration int
}

// ArchiveHistory returns one page of the permanent history. The cursor is
// view_at rather than an offset: the archive grows at the top every hour, so an
// offset page would repeat or skip rows between requests.
func ArchiveHistory(params ArchiveHistoryParams) (*models.ClientHistoryPage, error) {
	if params.Limit <= 0 {
		params.Limit = 40
	}
	if params.Limit > 100 {
		params.Limit = 100
	}

	var tables []string
	if params.Year > 0 {
		name := fmt.Sprintf("bilibili_history_%d", params.Year)
		if exists, _ := GetSQLiteDB().TableExists(name); !exists {
			return &models.ClientHistoryPage{Records: []models.ClientVideo{}, SupportsFiltering: true}, nil
		}
		tables = []string{name}
	} else {
		var err error
		if tables, err = yearTables(); err != nil {
			return nil, err
		}
	}

	conn := GetSQLiteDB().GetDB()
	keyword := strings.TrimSpace(params.Keyword)
	mainCategory := strings.TrimSpace(params.MainCategory)
	subCategory := strings.TrimSpace(params.SubCategory)

	// Filters that define which rows are eligible. Built once and reused for
	// every year table; the cursor is applied separately, after dedupe, so an
	// older session of an already-seen bvid can never re-enter on a later page.
	where := []string{"bvid != ''"}
	args := []interface{}{}
	if keyword != "" {
		where = append(where, "(title LIKE ? OR long_title LIKE ? OR author_name LIKE ?)")
		like := "%" + keyword + "%"
		args = append(args, like, like, like)
	}
	if params.Business != "" {
		where = append(where, "COALESCE(business, '') = ?")
		args = append(args, params.Business)
	}
	if mainCategory != "" {
		where = append(where, "COALESCE(main_category, '') = ?")
		args = append(args, mainCategory)
	}
	if subCategory != "" {
		where = append(where, "COALESCE(tag_name, '') = ?")
		args = append(args, subCategory)
	}
	if params.MinDuration > 0 {
		where = append(where, "COALESCE(duration, 0) >= ?")
		args = append(args, params.MinDuration)
	}
	if params.MaxDuration > 0 {
		where = append(where, "COALESCE(duration, 0) <= ?")
		args = append(args, params.MaxDuration)
	}
	filterSQL := strings.Join(where, " AND ")

	// The composite cursor keeps paging stable when several sessions share one
	// second. It is applied to the deduplicated set (dedupe) or the raw rows
	// (non-dedupe); never to the inner candidates of a dedupe query.
	cursorWhere := "1=1"
	cursorArgs := []interface{}{}
	if params.Cursor > 0 {
		if params.CursorBvid != "" {
			cursorWhere = "(view_at < ? OR (view_at = ? AND bvid > ?))"
			cursorArgs = append(cursorArgs, params.Cursor, params.Cursor, params.CursorBvid)
		} else {
			cursorWhere = "view_at < ?"
			cursorArgs = append(cursorArgs, params.Cursor)
		}
	}

	page := &models.ClientHistoryPage{Records: []models.ClientVideo{}, SupportsFiltering: true}
	var merged []models.ClientVideo

	if params.Dedupe {
		// Global dedupe across ALL year tables in one query. A bvid seen in two
		// years (re-watched across New Year) must keep only its newest session;
		// collapsing per table and de-duplicating the current page was not enough
		// because the older year's session could land on a later page.
		//
		// UNION ALL every table's eligible rows, rank by bvid over the combined
		// set, keep rn = 1, then apply the cursor and take one page. Because the
		// cursor runs on the globally deduplicated set, every older session is
		// already gone and cannot reappear after we page past the winner.
		unions := make([]string, 0, len(tables))
		queryArgs := make([]interface{}, 0, len(tables)*len(args)+len(cursorArgs)+1)
		for _, table := range tables {
			unions = append(unions, fmt.Sprintf("SELECT %s FROM %s WHERE %s",
				clientVideoDedupeInner, table, filterSQL))
			queryArgs = append(queryArgs, args...)
		}
		query := fmt.Sprintf(`SELECT %s FROM (
			SELECT %s, ROW_NUMBER() OVER (PARTITION BY bvid ORDER BY view_at DESC, bvid ASC) AS rn
			FROM (%s)
		) WHERE rn = 1 AND %s ORDER BY view_at DESC, bvid ASC LIMIT ?`,
			clientVideoDedupeOuter, clientVideoDedupeOuter,
			strings.Join(unions, " UNION ALL "), cursorWhere)
		queryArgs = append(queryArgs, cursorArgs...)
		queryArgs = append(queryArgs, params.Limit)
		rows, err := conn.Query(query, queryArgs...)
		if err != nil {
			return nil, err
		}
		merged, err = scanClientVideos(rows)
		if err != nil {
			return nil, err
		}
	} else {
		// Raw paging: keep every session, applying the cursor to the same WHERE
		// as the filters in each table.
		for _, table := range tables {
			innerArgs := append([]interface{}{}, args...)
			innerArgs = append(innerArgs, cursorArgs...)
			query := fmt.Sprintf("SELECT %s FROM %s WHERE %s AND %s ORDER BY view_at DESC, bvid ASC LIMIT ?",
				clientVideoColumns, table, filterSQL, cursorWhere)
			innerArgs = append(innerArgs, params.Limit)
			rows, err := conn.Query(query, innerArgs...)
			if err != nil {
				continue
			}
			items, err := scanClientVideos(rows)
			if err != nil {
				continue
			}
			merged = append(merged, items...)
		}
		// Newest first; bvid is the tie-breaker so paging is stable across
		// tables even when several sessions share one second.
		sort.SliceStable(merged, func(i, j int) bool {
			if merged[i].ViewAt != merged[j].ViewAt {
				return merged[i].ViewAt > merged[j].ViewAt
			}
			return merged[i].Bvid < merged[j].Bvid
		})
		if len(merged) > params.Limit {
			merged = merged[:params.Limit]
		}
	}

	if len(merged) == 0 {
		return page, nil
	}
	page.Records = merged
	// The cursor is the last displayed row of the globally deduplicated set;
	// advancing from it neither repeats nor skips rows.
	if len(merged) == params.Limit {
		last := merged[len(merged)-1]
		page.Next = last.ViewAt
		page.NextBvid = last.Bvid
	}
	return page, nil
}

// WatchSummary summarizes one month (or a whole year when month is 0). The
// definitions match computeSummary in report.go: 深夜 is 22:00–06:00 and the
// duration is the videos' own length, so a summary and the web report agree.
func WatchSummary(year, month int) (*models.ClientSummary, error) {
	if year <= 0 {
		year = time.Now().Year()
	}
	result := &models.ClientSummary{Year: year, Month: month}
	name := fmt.Sprintf("bilibili_history_%d", year)
	if exists, _ := GetSQLiteDB().TableExists(name); !exists {
		return result, nil
	}

	start := time.Date(year, time.January, 1, 0, 0, 0, 0, time.Local)
	end := time.Date(year+1, time.January, 1, 0, 0, 0, 0, time.Local)
	if month >= 1 && month <= 12 {
		start = time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
		end = start.AddDate(0, 1, 0)
	}

	var finished, lateNight sql.NullInt64
	err := GetSQLiteDB().GetDB().QueryRow(fmt.Sprintf(`SELECT
			COUNT(*),
			COALESCE(SUM(COALESCE(duration, 0)), 0),
			COUNT(DISTINCT author_mid),
			COUNT(DISTINCT dt),
			COALESCE(SUM(CASE WHEN is_finish = 1 OR progress = -1 OR (duration > 0 AND progress >= duration) THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN CAST(strftime('%%H', view_at, 'unixepoch', 'localtime') AS INTEGER) >= 22
				OR CAST(strftime('%%H', view_at, 'unixepoch', 'localtime') AS INTEGER) < 6 THEN 1 ELSE 0 END), 0)
		FROM %s WHERE view_at >= ? AND view_at < ? AND bvid != ''`, name),
		start.Unix(), end.Unix()).Scan(&result.Videos, &result.Seconds, &result.UniqueAuthors,
		&result.UniqueDays, &finished, &lateNight)
	if err != nil {
		return result, err
	}
	result.Finished = int(finished.Int64)
	if result.Videos > 0 {
		result.FinishedRate = float64(result.Finished) / float64(result.Videos)
		result.LateNightRatio = float64(lateNight.Int64) / float64(result.Videos)
	}
	return result, nil
}

// WatchLaterParams describes one page of the archived 稍后再看 mirror.
type WatchLaterParams struct {
	Page         int
	Size         int
	MainCategory string
	SubCategory  string
	MinDuration  int
	MaxDuration  int
}

// WatchLaterPage reads the archived 稍后再看 mirror. A deployment that never
// synced it has no database file, which is an empty list rather than an error.
func WatchLaterPage(params WatchLaterParams) (*models.ClientWatchLaterPage, error) {
	if params.Page <= 0 {
		params.Page = 1
	}
	if params.Size <= 0 {
		params.Size = 40
	}
	if params.Size > 100 {
		params.Size = 100
	}
	result := &models.ClientWatchLaterPage{
		Records: []models.ClientWatchLaterItem{}, Page: params.Page, Size: params.Size,
		SupportsFiltering: true,
	}
	conn := GetWatchLaterDB()
	if conn == nil {
		return result, nil
	}

	where := []string{"bvid != ''"}
	args := []interface{}{}
	mainCategory := strings.TrimSpace(params.MainCategory)
	subCategory := strings.TrimSpace(params.SubCategory)
	if mainCategory != "" {
		mapping, err := GetCategoryMainMapping()
		if err != nil {
			return nil, err
		}
		subcategories := make([]string, 0)
		for name, parent := range mapping {
			if parent == mainCategory {
				subcategories = append(subcategories, name)
			}
		}
		if len(subcategories) == 0 {
			return result, nil
		}
		sort.Strings(subcategories)
		placeholders := strings.TrimSuffix(strings.Repeat("?,", len(subcategories)), ",")
		where = append(where, "COALESCE(tname, '') IN ("+placeholders+")")
		for _, name := range subcategories {
			args = append(args, name)
		}
	}
	if subCategory != "" {
		where = append(where, "COALESCE(tname, '') = ?")
		args = append(args, subCategory)
	}
	if params.MinDuration > 0 {
		where = append(where, "COALESCE(duration, 0) >= ?")
		args = append(args, params.MinDuration)
	}
	if params.MaxDuration > 0 {
		where = append(where, "COALESCE(duration, 0) <= ?")
		args = append(args, params.MaxDuration)
	}
	condition := strings.Join(where, " AND ")
	if err := conn.QueryRow("SELECT COUNT(*) FROM watchlater_videos WHERE "+condition, args...).Scan(&result.Total); err != nil {
		return nil, err
	}
	queryArgs := append(append([]interface{}{}, args...), params.Size, (params.Page-1)*params.Size)
	rows, err := conn.Query(`SELECT bvid, COALESCE(title, ''), COALESCE(pic, ''), COALESCE(owner_name, ''),
			COALESCE(duration, 0), COALESCE(add_at, 0), COALESCE(view, 0), COALESCE(tname, '')
		FROM watchlater_videos WHERE `+condition+` ORDER BY add_at DESC, bvid ASC LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	mapping, _ := GetCategoryMainMapping()
	for rows.Next() {
		var item models.ClientWatchLaterItem
		if rows.Scan(&item.Bvid, &item.Title, &item.Cover, &item.Author, &item.Duration,
			&item.AddAt, &item.View, &item.SubCategory) == nil {
			item.MainCategory = mapping[item.SubCategory]
			result.Records = append(result.Records, item)
		}
	}
	return result, nil
}

// FavoriteFolders reads the archived 收藏夹 list.
func FavoriteFolders() ([]models.ClientFavoriteFolder, error) {
	folders := []models.ClientFavoriteFolder{}
	conn := GetFavoritesDB()
	if conn == nil {
		return folders, nil
	}
	rows, err := conn.Query(`SELECT media_id, COALESCE(title, ''), COALESCE(cover, ''),
			COALESCE(media_count, 0), COALESCE(mtime, 0)
		FROM favorites_folder ORDER BY mtime DESC`)
	if err != nil {
		return folders, err
	}
	defer rows.Close()
	for rows.Next() {
		var folder models.ClientFavoriteFolder
		if rows.Scan(&folder.MediaID, &folder.Title, &folder.Cover, &folder.MediaCount, &folder.Mtime) == nil {
			folders = append(folders, folder)
		}
	}
	return folders, nil
}

// FavoriteContents reads one page of an archived 收藏夹. Rows whose bvid was
// only ever stored in bv_id (older syncs) still get an id, so the client can
// look them up like any other video.
func FavoriteContents(mediaID int64, page, size int) ([]models.ClientFavoriteItem, int, error) {
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 40
	}
	if size > 100 {
		size = 100
	}
	items := []models.ClientFavoriteItem{}
	conn := GetFavoritesDB()
	if conn == nil {
		return items, 0, nil
	}
	var total int
	if err := conn.QueryRow("SELECT COUNT(*) FROM favorites_content WHERE media_id = ?", mediaID).Scan(&total); err != nil {
		return items, 0, err
	}
	rows, err := conn.Query(`SELECT COALESCE(NULLIF(bvid, ''), COALESCE(bv_id, '')), COALESCE(title, ''),
			COALESCE(cover, ''), COALESCE(creator_name, ''), COALESCE(upper_mid, 0),
			COALESCE(duration, 0), COALESCE(fav_time, 0)
		FROM favorites_content WHERE media_id = ? ORDER BY fav_time DESC, COALESCE(NULLIF(bvid, ''), COALESCE(bv_id, '')) ASC LIMIT ? OFFSET ?`,
		mediaID, size, (page-1)*size)
	if err != nil {
		return items, 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var item models.ClientFavoriteItem
		if rows.Scan(&item.Bvid, &item.Title, &item.Cover, &item.Author, &item.UpperMid,
			&item.Duration, &item.FavTime) == nil {
			items = append(items, item)
		}
	}
	return items, total, nil
}
