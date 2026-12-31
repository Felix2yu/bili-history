package database

import (
	"database/sql"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"bilibili-history-go/internal/models"
	"bilibili-history-go/internal/utils"
)

// historyColumns 定义列表查询所需的列，避免 SELECT * 的性能开销
const historyColumns = "id, title, long_title, cover, covers, uri, oid, epid, bvid, page, cid, part, business, dt, videos, author_name, author_face, author_mid, view_at, progress, badge, show_title, duration, current, total, new_desc, is_finish, is_fav, kid, tag_name, live_status, main_category, remark, remark_time, status"

type HistoryQueryParams struct {
	Page         int
	Size         int
	SortOrder    int
	TagName      string
	MainCategory string
	DateRange    string
	Business     string
	// Year 非空时只查该年份表（前端年份选择器用它收窄范围）。
	Year           string
	UseLocalImages bool
	UseSessdata    bool
}

type HistorySearchParams struct {
	Page           int
	Size           int
	SortOrder      int
	Search         string
	SearchType     string
	UseLocalImages bool
	UseSessdata    bool
}

func GetHistoryPage(params HistoryQueryParams) (*models.PagedResponse, []int, error) {
	db := GetSQLiteDB()
	conn := db.GetDB()
	if conn == nil {
		return nil, nil, fmt.Errorf("database not initialized")
	}

	availableYears, err := db.GetAvailableYears()
	if err != nil {
		return nil, nil, err
	}

	var queries []string
	var paramsList []interface{}

	var startTimestamp, endTimestamp int64
	if params.DateRange != "" {
		parts := strings.Split(params.DateRange, "-")
		if len(parts) == 2 {
			startTime, err := time.ParseInLocation("20060102", parts[0], time.Local)
			if err == nil {
				startTimestamp = startTime.Unix()
			}
			endTime, err := time.ParseInLocation("20060102", parts[1], time.Local)
			if err == nil {
				endTimestamp = endTime.Unix() + 86400
			}
		}
	}

	for _, year := range availableYears {
		// 指定年份时只扫对应表，避免翻一次页把其它年份也聚合进来。
		if params.Year != "" && strconv.Itoa(year) != params.Year {
			continue
		}
		tableName := fmt.Sprintf("bilibili_history_%d", year)
		exists, _ := db.TableExists(tableName)
		if !exists {
			continue
		}

		query := fmt.Sprintf("SELECT %s FROM %s WHERE 1=1", historyColumns, tableName)

		if startTimestamp > 0 && endTimestamp > 0 {
			query += " AND view_at >= ? AND view_at < ?"
			paramsList = append(paramsList, startTimestamp, endTimestamp)
		}

		if params.MainCategory != "" {
			query += " AND main_category = ?"
			paramsList = append(paramsList, params.MainCategory)
		} else if params.TagName != "" {
			query += " AND tag_name = ?"
			paramsList = append(paramsList, params.TagName)
		}

		if params.Business != "" {
			query += " AND business = ?"
			paramsList = append(paramsList, params.Business)
		} else {
			query += " AND business NOT IN ('live', 'article', 'article-list')"
		}

		queries = append(queries, query)
	}

	if len(queries) == 0 {
		return &models.PagedResponse{
			Records: []models.HistoryRecord{},
			Total:   0,
			Size:    params.Size,
			Current: params.Page,
		}, availableYears, nil
	}

	baseQuery := strings.Join(queries, " UNION ALL ")

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM (%s)", baseQuery)
	var total int64
	err = conn.QueryRow(countQuery, paramsList...).Scan(&total)
	if err != nil {
		return nil, nil, err
	}

	sortDir := "DESC"
	if params.SortOrder == 1 {
		sortDir = "ASC"
	}

	finalQuery := fmt.Sprintf(`
		SELECT %s FROM (%s)
		ORDER BY view_at %s, bvid ASC
		LIMIT ? OFFSET ?
	`, historyColumns, baseQuery, sortDir)

	queryParams := make([]interface{}, len(paramsList))
	copy(queryParams, paramsList)
	queryParams = append(queryParams, params.Size, (params.Page-1)*params.Size)

	rows, err := conn.Query(finalQuery, queryParams...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	records, err := scanHistoryRecords(rows)
	if err != nil {
		return nil, nil, err
	}

	processedRecords := processRecords(records, params.UseLocalImages, params.UseSessdata)

	return &models.PagedResponse{
		Records: processedRecords,
		Total:   total,
		Size:    params.Size,
		Current: params.Page,
	}, availableYears, nil
}

func GetHistoryDates() ([]string, error) {
	db := GetSQLiteDB()
	conn := db.GetDB()
	if conn == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	availableYears, err := db.GetAvailableYears()
	if err != nil {
		return nil, err
	}

	var queries []string
	for _, year := range availableYears {
		tableName := fmt.Sprintf("bilibili_history_%d", year)
		exists, _ := db.TableExists(tableName)
		if !exists {
			continue
		}
		queries = append(queries, fmt.Sprintf(
			"SELECT DISTINCT strftime('%%Y%%m%%d', datetime(view_at, 'unixepoch', 'localtime')) AS dt FROM %s WHERE business NOT IN ('live', 'article', 'article-list')",
			tableName,
		))
	}

	if len(queries) == 0 {
		return []string{}, nil
	}

	baseQuery := strings.Join(queries, " UNION ALL ")
	finalQuery := fmt.Sprintf("SELECT dt FROM (%s) ORDER BY dt DESC", baseQuery)

	rows, err := conn.Query(finalQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dates []string
	for rows.Next() {
		var dt string
		if err := rows.Scan(&dt); err != nil {
			continue
		}
		if dt != "" {
			dates = append(dates, dt)
		}
	}
	return dates, nil
}

func SearchHistory(params HistorySearchParams) (*models.PagedResponse, []int, error) {
	db := GetSQLiteDB()
	conn := db.GetDB()
	if conn == nil {
		return nil, nil, fmt.Errorf("database not initialized")
	}

	availableYears, err := db.GetAvailableYears()
	if err != nil {
		return nil, nil, err
	}

	var subQueries []string
	var baseParams []interface{}

	fieldMap := map[string]string{
		"title":  "title",
		"author": "author_name",
		"tag":    "tag_name",
		"remark": "remark",
	}

	var whereClause string
	var searchParams []interface{}

	if params.Search != "" {
		searchKeyword := strings.TrimSpace(params.Search)
		if searchKeyword != "" {
			var fieldConditions []string

			if params.SearchType == "all" || params.SearchType == "" {
				for _, field := range fieldMap {
					fieldConditions = append(fieldConditions, fmt.Sprintf("%s LIKE ?", field))
					searchParams = append(searchParams, "%"+searchKeyword+"%")
				}
			} else {
				field, ok := fieldMap[params.SearchType]
				if ok {
					fieldConditions = append(fieldConditions, fmt.Sprintf("%s LIKE ?", field))
					searchParams = append(searchParams, "%"+searchKeyword+"%")
				}
			}

			if len(fieldConditions) > 0 {
				whereClause = "WHERE (" + strings.Join(fieldConditions, " OR ") + ")"
			}
		}
	}

	for _, year := range availableYears {
		tableName := fmt.Sprintf("bilibili_history_%d", year)
		exists, _ := db.TableExists(tableName)
		if !exists {
			continue
		}

		var businessFilter string
		if whereClause == "" {
			businessFilter = "WHERE business NOT IN ('live', 'article', 'article-list')"
		} else {
			businessFilter = whereClause + " AND business NOT IN ('live', 'article', 'article-list')"
		}

		subQuery := fmt.Sprintf("SELECT %s FROM %s %s", historyColumns, tableName, businessFilter)
		subQueries = append(subQueries, subQuery)
		baseParams = append(baseParams, searchParams...)
	}

	if len(subQueries) == 0 {
		return &models.PagedResponse{
			Records: []models.HistoryRecord{},
			Total:   0,
			Size:    params.Size,
			Current: params.Page,
		}, availableYears, nil
	}

	baseQuery := strings.Join(subQueries, " UNION ALL ")

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM (%s)", baseQuery)
	var total int64
	err = conn.QueryRow(countQuery, baseParams...).Scan(&total)
	if err != nil {
		return nil, nil, err
	}

	sortDir := "DESC"
	if params.SortOrder == 1 {
		sortDir = "ASC"
	}

	query := fmt.Sprintf(`
		SELECT %s FROM (%s)
		ORDER BY view_at %s, bvid ASC
		LIMIT ? OFFSET ?
	`, historyColumns, baseQuery, sortDir)

	queryParams := make([]interface{}, len(baseParams))
	copy(queryParams, baseParams)
	queryParams = append(queryParams, params.Size, (params.Page-1)*params.Size)

	rows, err := conn.Query(query, queryParams...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	records, err := scanHistoryRecords(rows)
	if err != nil {
		return nil, nil, err
	}

	processedRecords := processRecords(records, params.UseLocalImages, params.UseSessdata)

	return &models.PagedResponse{
		Records: processedRecords,
		Total:   total,
		Size:    params.Size,
		Current: params.Page,
	}, availableYears, nil
}

func scanHistoryRecords(rows *sql.Rows) ([]models.HistoryRecord, error) {
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	var records []models.HistoryRecord

	for rows.Next() {
		record := models.HistoryRecord{}
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))

		for i := range columns {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			continue
		}

		for i, col := range columns {
			val := values[i]
			if val == nil {
				continue
			}

			switch col {
			case "id":
				record.ID = toInt64(val)
			case "title":
				record.Title = toString(val)
			case "long_title":
				record.LongTitle = toString(val)
			case "cover":
				record.Cover = toString(val)
			case "covers":
				record.Covers = toString(val)
			case "uri":
				record.URI = toString(val)
			case "oid":
				record.OID = toInt64(val)
			case "epid":
				record.Epid = toInt64(val)
			case "bvid":
				record.Bvid = toString(val)
			case "page":
				record.Page = toInt(val)
			case "cid":
				record.Cid = toInt64(val)
			case "part":
				record.Part = toString(val)
			case "business":
				record.Business = toString(val)
			case "dt":
				record.Dt = toInt(val)
			case "videos":
				record.Videos = toInt(val)
			case "author_name":
				record.AuthorName = toString(val)
			case "author_face":
				record.AuthorFace = toString(val)
			case "author_mid":
				record.AuthorMid = toInt64(val)
			case "view_at":
				record.ViewAt = toInt64(val)
			case "progress":
				record.Progress = toInt(val)
			case "badge":
				record.Badge = toString(val)
			case "show_title":
				record.ShowTitle = toString(val)
			case "duration":
				record.Duration = toInt(val)
			case "current":
				record.Current = toString(val)
			case "total":
				record.Total = toInt(val)
			case "new_desc":
				record.NewDesc = toString(val)
			case "is_finish":
				record.IsFinish = toInt(val)
			case "is_fav":
				record.IsFav = toInt(val)
			case "kid":
				record.Kid = toInt64(val)
			case "tag_name":
				record.TagName = toString(val)
			case "live_status":
				record.LiveStatus = toInt(val)
			case "main_category":
				record.MainCategory = toString(val)
			case "remark":
				record.Remark = toString(val)
			case "remark_time":
				record.RemarkTime = toInt64(val)
			case "status":
				record.Status = toInt(val)
			}
		}

		records = append(records, record)
	}

	return records, nil
}

func toInt64(val interface{}) int64 {
	switch v := val.(type) {
	case int64:
		return v
	case int:
		return int64(v)
	case float64:
		return int64(v)
	default:
		return 0
	}
}

func toInt(val interface{}) int {
	switch v := val.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	default:
		return 0
	}
}

func toString(val interface{}) string {
	switch v := val.(type) {
	case string:
		return v
	case []byte:
		return string(v)
	default:
		return ""
	}
}

func processRecords(records []models.HistoryRecord, useLocalImages, useSessdata bool) []map[string]interface{} {
	result := make([]map[string]interface{}, 0, len(records))

	tnameMap := getTnameMapForRecords(records)

	for _, record := range records {
		processed := processRecord(record, useLocalImages, useSessdata)
		if processed["tag_name"] == "" || processed["tag_name"] == nil {
			if tname, ok := tnameMap[record.Bvid]; ok && tname != "" {
				processed["tag_name"] = tname
				processed["tname"] = tname
			}
		}
		result = append(result, processed)
	}
	return result
}

func getTnameMapForRecords(records []models.HistoryRecord) map[string]string {
	tnameMap := make(map[string]string)
	if len(records) == 0 {
		return tnameMap
	}

	db := GetSQLiteDB()
	conn := db.GetDB()
	if conn == nil {
		return tnameMap
	}

	bvids := make([]string, 0, len(records))
	seen := make(map[string]bool)
	for _, r := range records {
		if r.Bvid != "" && !seen[r.Bvid] {
			bvids = append(bvids, r.Bvid)
			seen[r.Bvid] = true
		}
	}

	if len(bvids) == 0 {
		return tnameMap
	}

	placeholders := make([]string, len(bvids))
	args := make([]interface{}, len(bvids))
	for i, bvid := range bvids {
		placeholders[i] = "?"
		args[i] = bvid
	}

	query := fmt.Sprintf("SELECT bvid, tname FROM video_base_info WHERE bvid IN (%s)", strings.Join(placeholders, ","))
	rows, err := conn.Query(query, args...)
	if err != nil {
		return tnameMap
	}
	defer rows.Close()

	for rows.Next() {
		var bvid, tname string
		if err := rows.Scan(&bvid, &tname); err == nil {
			tnameMap[bvid] = tname
		}
	}

	return tnameMap
}

func processRecord(record models.HistoryRecord, useLocalImages, useSessdata bool) map[string]interface{} {
	result := map[string]interface{}{
		"id":            record.ID,
		"title":         record.Title,
		"long_title":    record.LongTitle,
		"cover":         processImageURL(record.Cover, useLocalImages, useSessdata),
		"author_face":   processImageURL(record.AuthorFace, useLocalImages, useSessdata),
		"uri":           record.URI,
		"oid":           record.OID,
		"epid":          record.Epid,
		"bvid":          record.Bvid,
		"page":          record.Page,
		"cid":           record.Cid,
		"part":          record.Part,
		"business":      record.Business,
		"dt":            record.Dt,
		"videos":        record.Videos,
		"author_name":   record.AuthorName,
		"author_mid":    record.AuthorMid,
		"view_at":       record.ViewAt,
		"progress":      record.Progress,
		"badge":         record.Badge,
		"show_title":    record.ShowTitle,
		"duration":      record.Duration,
		"current":       record.Current,
		"total":         record.Total,
		"new_desc":      record.NewDesc,
		"is_finish":     record.IsFinish,
		"is_fav":        record.IsFav,
		"kid":           record.Kid,
		"tag_name":      record.TagName,
		"tname":         record.TagName,
		"live_status":   record.LiveStatus,
		"main_category": record.MainCategory,
		"remark":        record.Remark,
		"remark_time":   record.RemarkTime,
		"status":        record.Status,
		"original_url":  buildOriginalURL(record),
		"view_time":     utils.FormatDateTime(utils.TimestampToTime(record.ViewAt)),
	}

	if record.Covers != "" {
		var coversList []string
		coversList = append(coversList, record.Covers)
		result["covers"] = coversList
	} else {
		result["covers"] = []string{}
	}

	return result
}

func processImageURL(url string, useLocal, useSessdata bool) string {
	if !useLocal || url == "" {
		if !useSessdata && strings.Contains(url, "?") {
			return strings.Split(url, "?")[0]
		}
		return url
	}
	return url
}

func buildOriginalURL(record models.HistoryRecord) string {
	uri := strings.TrimSpace(record.URI)
	if uri != "" {
		return uri
	}

	business := strings.ToLower(strings.TrimSpace(record.Business))
	bvid := strings.TrimSpace(record.Bvid)
	page := record.Page
	oid := record.OID
	epid := record.Epid

	switch business {
	case "archive":
		if bvid != "" {
			url := fmt.Sprintf("https://www.bilibili.com/video/%s", bvid)
			if page > 1 {
				url = fmt.Sprintf("%s?p=%d", url, page)
			}
			return url
		}
	case "pgc":
		if epid > 0 {
			return fmt.Sprintf("https://www.bilibili.com/bangumi/play/ep%d", epid)
		}
		if oid > 0 {
			return fmt.Sprintf("https://www.bilibili.com/bangumi/play/ss%d", oid)
		}
	case "live":
		if oid > 0 {
			return fmt.Sprintf("https://live.bilibili.com/%d", oid)
		}
	case "article", "article-list":
		if oid > 0 {
			return fmt.Sprintf("https://www.bilibili.com/read/cv%d", oid)
		}
	}

	if bvid != "" {
		return fmt.Sprintf("https://www.bilibili.com/video/%s", bvid)
	}

	return ""
}

func GetRemarkByBvidAndViewAt(bvid string, viewAt int64) (string, int64, error) {
	db := GetSQLiteDB()
	conn := db.GetDB()
	if conn == nil {
		return "", 0, fmt.Errorf("database not initialized")
	}

	year := utils.GetYearFromTimestamp(viewAt)
	tableName := fmt.Sprintf("bilibili_history_%d", year)

	exists, _ := db.TableExists(tableName)
	if !exists {
		return "", 0, nil
	}

	var remark string
	var remarkTime int64
	err := conn.QueryRow(fmt.Sprintf(`
		SELECT remark, remark_time FROM %s WHERE bvid = ? AND view_at = ?
	`, tableName), bvid, viewAt).Scan(&remark, &remarkTime)
	if err != nil {
		return "", 0, nil
	}

	return remark, remarkTime, nil
}

// RemarkRow 是备注列表的一行（来自各年度历史表）。
type RemarkRow struct {
	Bvid         string `json:"bvid"`
	ViewAt       int64  `json:"view_at"`
	Title        string `json:"title"`
	Cover        string `json:"cover"`
	AuthorName   string `json:"author_name"`
	MainCategory string `json:"main_category"`
	Remark       string `json:"remark"`
	RemarkTime   int64  `json:"remark_time"`
}

// UpdateRemark 按 bvid + view_at 更新备注，返回受影响行数（0 表示记录不存在）。
func UpdateRemark(bvid string, viewAt int64, remark string) (int64, error) {
	db := GetSQLiteDB()
	if db == nil || db.GetDB() == nil {
		return 0, fmt.Errorf("database not initialized")
	}
	year := utils.GetYearFromTimestamp(viewAt)
	tableName := fmt.Sprintf("bilibili_history_%d", year)
	if exists, _ := db.TableExists(tableName); !exists {
		return 0, nil
	}
	stmt := fmt.Sprintf(
		"UPDATE %s SET remark = ?, remark_time = ? WHERE bvid = ? AND view_at = ?",
		tableName,
	)
	result, err := db.GetDB().Exec(stmt, remark, time.Now().Unix(), bvid, viewAt)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// ListRemarks 跨年度表汇总非空备注，按备注时间倒序分页。
func ListRemarks(page, size int) ([]RemarkRow, int, error) {
	tables, err := yearTables()
	if err != nil {
		return nil, 0, err
	}
	if page < 1 {
		page = 1
	}
	if size <= 0 || size > 200 {
		size = 10
	}
	db := GetSQLiteDB()
	conn := db.GetDB()

	rows := make([]RemarkRow, 0, size*2)
	for _, tableName := range tables {
		query := fmt.Sprintf(`SELECT bvid, view_at, COALESCE(title, ''), COALESCE(cover, ''),
			COALESCE(author_name, ''), COALESCE(main_category, ''), remark, remark_time
			FROM %s WHERE remark IS NOT NULL AND remark != ''`, tableName)
		tableRows, qerr := conn.Query(query)
		if qerr != nil {
			continue
		}
		for tableRows.Next() {
			var row RemarkRow
			if err := tableRows.Scan(&row.Bvid, &row.ViewAt, &row.Title, &row.Cover,
				&row.AuthorName, &row.MainCategory, &row.Remark, &row.RemarkTime); err == nil {
				rows = append(rows, row)
			}
		}
		tableRows.Close()
	}

	sort.Slice(rows, func(i, j int) bool {
		if rows[i].RemarkTime != rows[j].RemarkTime {
			return rows[i].RemarkTime > rows[j].RemarkTime
		}
		return rows[i].ViewAt > rows[j].ViewAt
	})

	total := len(rows)
	start := (page - 1) * size
	if start >= total {
		return []RemarkRow{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return rows[start:end], total, nil
}

// BatchGetRemarksByBvid retrieves remarks for multiple bvids in a single query per year table.
func BatchGetRemarksByBvid(bvids []string) map[string]map[string]interface{} {
	db := GetSQLiteDB()
	conn := db.GetDB()
	if conn == nil {
		return nil
	}

	result := make(map[string]map[string]interface{})
	if len(bvids) == 0 {
		return result
	}

	years, err := db.GetAvailableYears()
	if err != nil {
		return result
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

		query := fmt.Sprintf("SELECT bvid, remark, remark_time FROM %s WHERE bvid IN (%s) AND remark IS NOT NULL AND remark != '' ORDER BY view_at DESC, remark_time DESC", tableName, inClause)
		rows, err := conn.Query(query, args...)
		if err != nil {
			continue
		}
		for rows.Next() {
			var bvid, remark string
			var remarkTime int64
			if rows.Scan(&bvid, &remark, &remarkTime) == nil {
				// Only keep the first (most recent) remark per bvid
				if _, exists := result[bvid]; !exists {
					result[bvid] = map[string]interface{}{
						"remark":      remark,
						"remark_time": remarkTime,
					}
				}
			}
		}
		rows.Close()
	}
	return result
}

func InsertHistoryRecord(conn *sql.DB, tableName string, record *models.HistoryRecord) (bool, error) {
	// Check if a record with the same bvid already exists
	existsQuery := fmt.Sprintf("SELECT id, author_name, view_at FROM %s WHERE bvid = ? ORDER BY view_at DESC LIMIT 1", tableName)
	var existingID int64
	var existingAuthor string
	var existingViewAt int64
	err := conn.QueryRow(existsQuery, record.Bvid).Scan(&existingID, &existingAuthor, &existingViewAt)
	if err == nil {
		hoursSinceLastView := (record.ViewAt - existingViewAt) / 3600

		if hoursSinceLastView < 24 {
			// Within 24h — same viewing session, update progress
			updates := []string{}
			args := []interface{}{}

			if record.ViewAt > existingViewAt {
				updates = append(updates, "view_at = ?, progress = ?, current = ?")
				args = append(args, record.ViewAt, record.Progress, record.Current)
			}
			if existingAuthor == "" && record.AuthorName != "" {
				updates = append(updates, "author_name = ?, author_face = ?, author_mid = ?")
				args = append(args, record.AuthorName, record.AuthorFace, record.AuthorMid)
			}
			if record.Cover != "" {
				updates = append(updates, "cover = ?")
				args = append(args, record.Cover)
			}

			if len(updates) > 0 {
				args = append(args, existingID)
				updateQuery := fmt.Sprintf("UPDATE %s SET %s WHERE id = ?", tableName, strings.Join(updates, ", "))
				_, _ = conn.Exec(updateQuery, args...)
			}
			return false, nil
		}
		// Beyond 24h — new viewing session, fall through to insert
	}
	if err != nil && err != sql.ErrNoRows {
		return false, err
	}

	insertQuery := fmt.Sprintf(`
		INSERT INTO %s (
			title, long_title, cover, covers, uri, oid, epid, bvid, page,
			cid, part, business, dt, videos, author_name, author_face, author_mid,
			view_at, progress, badge, show_title, duration, current, total,
			new_desc, is_finish, is_fav, kid, tag_name, live_status, main_category,
			remark, remark_time
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, tableName)

	_, err = conn.Exec(insertQuery,
		record.Title, record.LongTitle, record.Cover, record.Covers, record.URI,
		record.OID, record.Epid, record.Bvid, record.Page, record.Cid,
		record.Part, record.Business, record.Dt, record.Videos,
		record.AuthorName, record.AuthorFace, record.AuthorMid,
		record.ViewAt, record.Progress, record.Badge, record.ShowTitle,
		record.Duration, record.Current, record.Total, record.NewDesc,
		record.IsFinish, record.IsFav, record.Kid, record.TagName,
		record.LiveStatus, record.MainCategory, record.Remark, record.RemarkTime,
	)

	if err != nil {
		return false, err
	}

	return true, nil
}

func GetVideoByCID(cid int64, useLocalImages, useSessdata bool) (map[string]interface{}, error) {
	db := GetSQLiteDB()
	conn := db.GetDB()
	if conn == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	availableYears, err := db.GetAvailableYears()
	if err != nil {
		return nil, err
	}

	var queries []string
	for _, year := range availableYears {
		tableName := fmt.Sprintf("bilibili_history_%d", year)
		exists, _ := db.TableExists(tableName)
		if !exists {
			continue
		}
		queries = append(queries, fmt.Sprintf(`
			SELECT
				id, title, long_title, cover, covers, uri, oid, epid, bvid, page,
				cid, part, business, dt, videos, author_name, author_face, author_mid,
				view_at, progress, badge, show_title, duration, current, total,
				new_desc, is_finish, is_fav, kid, tag_name, live_status, main_category,
				remark, remark_time
			FROM %s
			WHERE cid = %d
		`, tableName, cid))
	}

	if len(queries) == 0 {
		return nil, fmt.Errorf("未找到任何历史记录数据")
	}

	unionQuery := strings.Join(queries, " UNION ALL ") + " LIMIT 1"

	row := conn.QueryRow(unionQuery)

	record := models.HistoryRecord{}
	err = row.Scan(
		&record.ID, &record.Title, &record.LongTitle, &record.Cover, &record.Covers,
		&record.URI, &record.OID, &record.Epid, &record.Bvid, &record.Page,
		&record.Cid, &record.Part, &record.Business, &record.Dt, &record.Videos,
		&record.AuthorName, &record.AuthorFace, &record.AuthorMid, &record.ViewAt,
		&record.Progress, &record.Badge, &record.ShowTitle, &record.Duration,
		&record.Current, &record.Total, &record.NewDesc, &record.IsFinish,
		&record.IsFav, &record.Kid, &record.TagName, &record.LiveStatus,
		&record.MainCategory, &record.Remark, &record.RemarkTime,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("未找到CID为%d的视频记录", cid)
	}

	if err != nil {
		return nil, err
	}

	return processRecord(record, useLocalImages, useSessdata), nil
}

// UpdateHistoryTagNames 从 video_base_info.tname 回填历史记录的 tag_name
func UpdateHistoryTagNames() (int64, error) {
	db := GetSQLiteDB()
	conn := db.GetDB()
	if conn == nil {
		return 0, fmt.Errorf("database not initialized")
	}

	years, err := db.GetAvailableYears()
	if err != nil {
		return 0, err
	}

	var totalUpdated int64
	for _, year := range years {
		tableName := fmt.Sprintf("bilibili_history_%d", year)
		exists, _ := db.TableExists(tableName)
		if !exists {
			continue
		}

		query := fmt.Sprintf(`
			UPDATE %s SET tag_name = (
				SELECT tname FROM video_base_info WHERE video_base_info.bvid = %s.bvid
			)
			WHERE (tag_name IS NULL OR tag_name = '')
			AND bvid IN (SELECT bvid FROM video_base_info WHERE tname != '' AND tname IS NOT NULL)
		`, tableName, tableName)

		result, err := conn.Exec(query)
		if err != nil {
			continue
		}
		affected, _ := result.RowsAffected()
		totalUpdated += affected
	}

	return totalUpdated, nil
}

// DailyStat 是某一天（按本地时间）的观看条数与总时长。
type DailyStat struct {
	Count   int
	Seconds int
}

// dailyRange 把「MMDD + 年份」换算成本地时间的半开区间 [start, end)。
// 用区间谓词而不是 strftime(view_at)，才能吃到 view_at 索引：旧写法对列做函数
// 运算，每次调用都是整表扫描（线上单次约 95ms，首页一次要调上百次）。
func dailyRange(date string, year string) (int64, int64, bool) {
	date = strings.TrimSpace(date)
	if len(date) != 4 {
		return 0, 0, false
	}
	month, errM := strconv.Atoi(date[:2])
	day, errD := strconv.Atoi(date[2:])
	if errM != nil || errD != nil || month < 1 || month > 12 || day < 1 || day > 31 {
		return 0, 0, false
	}
	yearNum, errY := strconv.Atoi(strings.TrimSpace(year))
	if errY != nil || yearNum < 1970 || yearNum > 9999 {
		return 0, 0, false
	}
	start := time.Date(yearNum, time.Month(month), day, 0, 0, 0, 0, time.Local)
	// 日期溢出（如 0231）会被 time.Date 归一到下月，这里按归一后的结果继续，
	// 保证查询区间始终是"一整天"。
	end := start.AddDate(0, 0, 1)
	return start.Unix(), end.Unix(), true
}

// queryDailyStats 在给定区间内按天聚合，返回 MMDD → 统计值。
func queryDailyStats(conn *sql.DB, tableName string, start, end int64) (map[string]DailyStat, error) {
	rows, err := conn.Query(fmt.Sprintf(`
		SELECT strftime('%%m%%d', datetime(view_at, 'unixepoch', 'localtime')) AS day,
		       COUNT(*) AS cnt,
		       COALESCE(SUM(CASE WHEN progress = -1 THEN duration ELSE progress END), 0) AS total_seconds
		FROM %s
		WHERE view_at >= ? AND view_at < ?
		GROUP BY day
	`, tableName), start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]DailyStat)
	for rows.Next() {
		var day string
		var cnt, seconds int
		if err := rows.Scan(&day, &cnt, &seconds); err != nil {
			return nil, err
		}
		result[day] = DailyStat{Count: cnt, Seconds: seconds}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

// GetDailyStatsBatch 一次取回多个日期（MMDD）的统计，供列表页使用。
// 旧前端为页面上每个不同日期各发一次请求，一页 189 个日期就是 189 次整表扫描。
func GetDailyStatsBatch(dates []string, year string) (map[string]DailyStat, error) {
	db := GetSQLiteDB()
	conn := db.GetDB()
	if conn == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	tableName := fmt.Sprintf("bilibili_history_%s", year)
	exists, _ := db.TableExists(tableName)
	if !exists {
		return map[string]DailyStat{}, nil
	}

	wanted := make(map[string]bool, len(dates))
	var minStart, maxEnd int64
	for _, date := range dates {
		start, end, ok := dailyRange(date, year)
		if !ok {
			continue
		}
		wanted[date] = true
		if minStart == 0 || start < minStart {
			minStart = start
		}
		if end > maxEnd {
			maxEnd = end
		}
	}
	if len(wanted) == 0 {
		return map[string]DailyStat{}, nil
	}

	all, err := queryDailyStats(conn, tableName, minStart, maxEnd)
	if err != nil {
		return nil, err
	}
	result := make(map[string]DailyStat, len(wanted))
	for date := range wanted {
		if stat, ok := all[date]; ok {
			result[date] = stat
		} else {
			result[date] = DailyStat{}
		}
	}
	return result, nil
}

func GetDailyStats(date string, year string) (int, int, error) {
	db := GetSQLiteDB()
	conn := db.GetDB()
	if conn == nil {
		return 0, 0, fmt.Errorf("database not initialized")
	}

	var tableName string
	if year != "" {
		tableName = fmt.Sprintf("bilibili_history_%s", year)
		exists, _ := db.TableExists(tableName)
		if !exists {
			return 0, 0, nil
		}
	} else {
		availableYears, err := db.GetAvailableYears()
		if err != nil || len(availableYears) == 0 {
			return 0, 0, nil
		}
		tableName = fmt.Sprintf("bilibili_history_%d", availableYears[0])
		year = strconv.Itoa(availableYears[0])
	}

	start, end, ok := dailyRange(date, year)
	if !ok {
		return 0, 0, nil
	}

	// 单日统计直接复用区间聚合，保证与批量接口的统计口径完全一致。
	stats, err := queryDailyStats(conn, tableName, start, end)
	if err != nil {
		return 0, 0, err
	}
	stat, ok := stats[date]
	if !ok {
		return 0, 0, nil
	}
	return stat.Count, stat.Seconds, nil
}

func MarkVideoDeleted(bvid string) error {
	db := GetSQLiteDB()
	conn := db.GetDB()
	if conn == nil {
		return fmt.Errorf("database not initialized")
	}

	years, err := db.GetAvailableYears()
	if err != nil {
		return err
	}

	for _, year := range years {
		tableName := fmt.Sprintf("bilibili_history_%d", year)
		exists, _ := db.TableExists(tableName)
		if !exists {
			continue
		}
		if _, err := conn.Exec(fmt.Sprintf("UPDATE %s SET status = 1 WHERE bvid = ? AND (status IS NULL OR status = 0)", tableName), bvid); err != nil {
			utils.LogError("标记视频删除失败 table=%s bvid=%s: %v", tableName, bvid, err)
		}
	}
	return nil
}

func GetDeletedStatus(bvids []string) map[string]bool {
	db := GetSQLiteDB()
	conn := db.GetDB()
	if conn == nil {
		return nil
	}

	result := make(map[string]bool)
	if len(bvids) == 0 {
		return result
	}

	years, err := db.GetAvailableYears()
	if err != nil {
		return result
	}

	// Build IN clause placeholders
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

		query := fmt.Sprintf("SELECT DISTINCT bvid FROM %s WHERE bvid IN (%s) AND COALESCE(status, 0) = 1", tableName, inClause)
		rows, err := conn.Query(query, args...)
		if err != nil {
			continue
		}
		for rows.Next() {
			var bvid string
			if rows.Scan(&bvid) == nil {
				result[bvid] = true
			}
		}
		rows.Close()
	}
	return result
}

// HistoryExportRow 是导出链路需要的扁平行结构：字段编译期固定，避免整表
// 组装成 []map[string]interface{} 造成每行大量接口值与 map 分配。
type HistoryExportRow struct {
	ViewAt       int64
	Title        string
	AuthorName   string
	MainCategory string
	Duration     int64
	Bvid         string
	Cid          int64
}

// StreamHistoryRecords 逐行回调指定年份的历史记录（按观看时间倒序），供导出任务流式消费。
// 表不存在时直接返回 nil（与 GetAllHistoryRecords 的语义一致）。
func StreamHistoryRecords(year int, fn func(HistoryExportRow) error) error {
	db := GetSQLiteDB()
	conn := db.GetDB()
	if conn == nil {
		return fmt.Errorf("database not initialized")
	}
	tableName := fmt.Sprintf("bilibili_history_%d", year)
	if exists, _ := db.TableExists(tableName); !exists {
		return nil
	}
	query := fmt.Sprintf("SELECT COALESCE(view_at, 0), COALESCE(title, ''), COALESCE(author_name, ''), COALESCE(main_category, ''), COALESCE(duration, 0), COALESCE(bvid, ''), COALESCE(cid, 0) FROM %s ORDER BY view_at DESC", tableName)
	rows, err := conn.Query(query)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var r HistoryExportRow
		if err := rows.Scan(&r.ViewAt, &r.Title, &r.AuthorName, &r.MainCategory, &r.Duration, &r.Bvid, &r.Cid); err != nil {
			continue
		}
		if err := fn(r); err != nil {
			return err
		}
	}
	return rows.Err()
}

// GetAllHistoryRecords returns all records from a specific year's history table.
func GetAllHistoryRecords(year int) ([]map[string]interface{}, error) {
	db := GetSQLiteDB()
	conn := db.GetDB()
	if conn == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	tableName := fmt.Sprintf("bilibili_history_%d", year)
	exists, _ := db.TableExists(tableName)
	if !exists {
		return nil, nil
	}

	rows, err := conn.Query(fmt.Sprintf("SELECT %s FROM %s ORDER BY view_at DESC", historyColumns, tableName))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	var results []map[string]interface{}
	for rows.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range columns {
			valuePtrs[i] = &values[i]
		}
		if err := rows.Scan(valuePtrs...); err != nil {
			continue
		}
		result := make(map[string]interface{})
		for i, col := range columns {
			val := values[i]
			if val == nil {
				continue
			}
			switch v := val.(type) {
			case []byte:
				result[col] = string(v)
			default:
				result[col] = v
			}
		}
		results = append(results, result)
	}
	return results, nil
}

// GetBvidByOid 根据 oid 查询 bvid
func GetBvidByOid(oid string) (string, error) {
	db := GetSQLiteDB()
	conn := db.GetDB()
	if conn == nil {
		return "", fmt.Errorf("database not initialized")
	}

	availableYears, err := db.GetAvailableYears()
	if err != nil {
		return "", err
	}

	for _, year := range availableYears {
		tableName := fmt.Sprintf("bilibili_history_%d", year)
		exists, _ := db.TableExists(tableName)
		if !exists {
			continue
		}
		var bvid string
		err := conn.QueryRow(fmt.Sprintf("SELECT bvid FROM %s WHERE oid = ? LIMIT 1", tableName), oid).Scan(&bvid)
		if err == nil && bvid != "" {
			return bvid, nil
		}
	}
	return "", fmt.Errorf("未找到 oid=%s 对应的 bvid", oid)
}
