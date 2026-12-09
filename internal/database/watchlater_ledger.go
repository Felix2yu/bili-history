package database

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"bilibili-history-go/internal/utils"
)

// The official 稍后再看 list is capped at 1000 items by the server, so it can
// only ever be a "hot" working set. This ledger is the authoritative local
// record of everything that was ever put there: it is never pruned, and the
// rotation engine moves rows between hot (in the official list) and cold
// (parked locally) without losing a single video.
type LedgerState string

const (
	LedgerStateHot             LedgerState = "hot"
	LedgerStateCold            LedgerState = "cold"
	LedgerStateConsumed        LedgerState = "consumed"
	LedgerStateDropped         LedgerState = "dropped"
	LedgerStateUnavailable     LedgerState = "unavailable"
	LedgerStateRemovedExternal LedgerState = "removed_external"
)

// LedgerStates is the closed set the API accepts as a filter.
var LedgerStates = []string{
	string(LedgerStateHot),
	string(LedgerStateCold),
	string(LedgerStateConsumed),
	string(LedgerStateDropped),
	string(LedgerStateUnavailable),
	string(LedgerStateRemovedExternal),
}

func IsValidLedgerState(state string) bool {
	for _, s := range LedgerStates {
		if s == state {
			return true
		}
	}
	return false
}

const watchLaterLedgerSchema = `
CREATE TABLE IF NOT EXISTS watchlater_ledger (
    bvid TEXT PRIMARY KEY,
    aid INTEGER NOT NULL DEFAULT 0,
    title TEXT NOT NULL DEFAULT '',
    pic TEXT NOT NULL DEFAULT '',
    desc TEXT NOT NULL DEFAULT '',
    duration INTEGER NOT NULL DEFAULT 0,
    tid INTEGER NOT NULL DEFAULT 0,
    tname TEXT NOT NULL DEFAULT '',
    owner_mid INTEGER NOT NULL DEFAULT 0,
    owner_name TEXT NOT NULL DEFAULT '',
    owner_face TEXT NOT NULL DEFAULT '',
    pubdate INTEGER NOT NULL DEFAULT 0,
    first_seen_at INTEGER NOT NULL DEFAULT 0,
    last_seen_at INTEGER NOT NULL DEFAULT 0,
    first_add_at INTEGER NOT NULL DEFAULT 0,
    last_add_at INTEGER NOT NULL DEFAULT 0,
    state TEXT NOT NULL DEFAULT 'hot',
    state_reason TEXT NOT NULL DEFAULT '',
    pinned INTEGER NOT NULL DEFAULT 0,
    priority INTEGER NOT NULL DEFAULT 0,
    tags TEXT NOT NULL DEFAULT '',
    note TEXT NOT NULL DEFAULT '',
    progress INTEGER NOT NULL DEFAULT 0,
    progress_at INTEGER NOT NULL DEFAULT 0,
    finished INTEGER NOT NULL DEFAULT 0,
    restore_count INTEGER NOT NULL DEFAULT 0,
    evict_count INTEGER NOT NULL DEFAULT 0,
    evicted_at INTEGER NOT NULL DEFAULT 0,
    restored_at INTEGER NOT NULL DEFAULT 0,
    consumed_at INTEGER NOT NULL DEFAULT 0,
    updated_at INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_wll_state ON watchlater_ledger(state, last_add_at DESC);
CREATE INDEX IF NOT EXISTS idx_wll_owner ON watchlater_ledger(owner_mid);
CREATE INDEX IF NOT EXISTS idx_wll_tid ON watchlater_ledger(tid);
CREATE INDEX IF NOT EXISTS idx_wll_progress ON watchlater_ledger(progress_at);

CREATE TABLE IF NOT EXISTS watchlater_ops (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    ts INTEGER NOT NULL,
    bvid TEXT NOT NULL,
    action TEXT NOT NULL,
    actor TEXT NOT NULL DEFAULT 'system',
    reason TEXT NOT NULL DEFAULT '',
    from_state TEXT NOT NULL DEFAULT '',
    to_state TEXT NOT NULL DEFAULT '',
    remote_ok INTEGER NOT NULL DEFAULT -1,
    remote_code INTEGER NOT NULL DEFAULT 0,
    detail TEXT NOT NULL DEFAULT '',
    run_id TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_wlo_bvid ON watchlater_ops(bvid, ts DESC);
CREATE INDEX IF NOT EXISTS idx_wlo_action ON watchlater_ops(action, ts DESC);

CREATE TABLE IF NOT EXISTS watchlater_sync_runs (
    id TEXT PRIMARY KEY,
    started_at INTEGER NOT NULL,
    finished_at INTEGER NOT NULL DEFAULT 0,
    remote_count INTEGER NOT NULL DEFAULT 0,
    list_len INTEGER NOT NULL DEFAULT 0,
    complete INTEGER NOT NULL DEFAULT 0,
    added INTEGER NOT NULL DEFAULT 0,
    updated INTEGER NOT NULL DEFAULT 0,
    consumed INTEGER NOT NULL DEFAULT 0,
    removed INTEGER NOT NULL DEFAULT 0,
    evicted INTEGER NOT NULL DEFAULT 0,
    error TEXT NOT NULL DEFAULT ''
);
`

// EnsureWatchLaterLedgerSchema creates the ledger tables. It is called once
// from GetWatchLaterDB so a fresh deployment is self-sufficient.
func EnsureWatchLaterLedgerSchema(db *sql.DB) error {
	if db == nil {
		return fmt.Errorf("watchlater database not available")
	}
	_, err := db.Exec(watchLaterLedgerSchema)
	return err
}

// WatchLaterLedgerItem is one row of the ledger as the API returns it.
type WatchLaterLedgerItem struct {
	Bvid         string `json:"bvid"`
	Aid          int64  `json:"aid"`
	Title        string `json:"title"`
	Pic          string `json:"pic"`
	Desc         string `json:"desc"`
	Duration     int    `json:"duration"`
	Tid          int    `json:"tid"`
	Tname        string `json:"tname"`
	OwnerMid     int64  `json:"owner_mid"`
	OwnerName    string `json:"owner_name"`
	OwnerFace    string `json:"owner_face"`
	Pubdate      int64  `json:"pubdate"`
	FirstSeenAt  int64  `json:"first_seen_at"`
	LastSeenAt   int64  `json:"last_seen_at"`
	FirstAddAt   int64  `json:"first_add_at"`
	LastAddAt    int64  `json:"last_add_at"`
	State        string `json:"state"`
	StateReason  string `json:"state_reason"`
	Pinned       bool   `json:"pinned"`
	Priority     int    `json:"priority"`
	Tags         string `json:"tags"`
	Note         string `json:"note"`
	Progress     int    `json:"progress"`
	ProgressAt   int64  `json:"progress_at"`
	Finished     bool   `json:"finished"`
	RestoreCount int    `json:"restore_count"`
	EvictCount   int    `json:"evict_count"`
	EvictedAt    int64  `json:"evicted_at"`
	RestoredAt   int64  `json:"restored_at"`
	ConsumedAt   int64  `json:"consumed_at"`
	UpdatedAt    int64  `json:"updated_at"`
	Link         string `json:"link"`
}

// LedgerUpsert is the metadata snapshot of one remote watch later item. Kept
// separate from WatchLaterVideo because the mirror table has no progress column
// and must keep its existing shape.
type LedgerUpsert struct {
	Bvid      string
	Aid       int64
	Title     string
	Pic       string
	Desc      string
	Duration  int
	Tid       int
	Tname     string
	OwnerMid  int64
	OwnerName string
	OwnerFace string
	Pubdate   int64
	AddAt     int64
	Progress  int
}

// UpsertLedgerFromRemote marks every item in the snapshot as hot and refreshes
// its metadata. first_seen_at is preserved on conflict; last_add_at follows the
// remote add_at so a re-added video sorts as new.
func UpsertLedgerFromRemote(items []LedgerUpsert, now int64) (added int, updated int, err error) {
	db := GetWatchLaterDB()
	if db == nil {
		return 0, 0, fmt.Errorf("watchlater database not available")
	}
	if len(items) == 0 {
		return 0, 0, nil
	}

	existing := make(map[string]struct{}, len(items))
	rows, err := db.Query("SELECT bvid FROM watchlater_ledger")
	if err != nil {
		return 0, 0, fmt.Errorf("load ledger keys: %w", err)
	}
	for rows.Next() {
		var bvid string
		if rows.Scan(&bvid) == nil {
			existing[bvid] = struct{}{}
		}
	}
	rows.Close()

	tx, err := db.Begin()
	if err != nil {
		return 0, 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`INSERT INTO watchlater_ledger
		(bvid, aid, title, pic, desc, duration, tid, tname, owner_mid, owner_name, owner_face,
		 pubdate, first_seen_at, last_seen_at, first_add_at, last_add_at,
		 state, state_reason, progress, progress_at, finished, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'hot', 'seen_remote', ?, ?, ?, ?)
		ON CONFLICT(bvid) DO UPDATE SET
			aid=excluded.aid, title=excluded.title, pic=excluded.pic, desc=excluded.desc,
			duration=excluded.duration, tid=excluded.tid, tname=excluded.tname,
			owner_mid=excluded.owner_mid, owner_name=excluded.owner_name, owner_face=excluded.owner_face,
			pubdate=excluded.pubdate, last_seen_at=excluded.last_seen_at,
			first_add_at=CASE WHEN watchlater_ledger.first_add_at = 0 THEN excluded.first_add_at ELSE watchlater_ledger.first_add_at END,
			last_add_at=CASE WHEN excluded.last_add_at > 0 THEN excluded.last_add_at ELSE watchlater_ledger.last_add_at END,
			progress=excluded.progress,
			progress_at=CASE WHEN excluded.progress > 0 AND excluded.progress <> watchlater_ledger.progress
			                 THEN excluded.updated_at ELSE watchlater_ledger.progress_at END,
			finished=excluded.finished,
			state='hot', state_reason='seen_remote', updated_at=excluded.updated_at`)
	if err != nil {
		return 0, 0, fmt.Errorf("prepare ledger upsert: %w", err)
	}
	defer stmt.Close()

	for _, v := range items {
		if v.Bvid == "" {
			continue
		}
		firstSeen := now
		firstAdd := v.AddAt
		if firstAdd <= 0 {
			firstAdd = now
		}
		finished := 0
		if v.Duration > 0 && v.Progress >= v.Duration {
			finished = 1
		}
		if _, err := stmt.Exec(v.Bvid, v.Aid, v.Title, v.Pic, v.Desc, v.Duration, v.Tid, v.Tname,
			v.OwnerMid, v.OwnerName, v.OwnerFace, v.Pubdate, firstSeen, now, firstAdd, firstAdd,
			v.Progress, v.ProgressAtOr(now), finished, now); err != nil {
			utils.LogError("Failed to upsert ledger %s: %v", v.Bvid, err)
			continue
		}
		if _, ok := existing[v.Bvid]; ok {
			updated++
		} else {
			added++
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, 0, fmt.Errorf("commit ledger upsert: %w", err)
	}
	return added, updated, nil
}

// ProgressAtOr is a helper so callers without an observation timestamp fall
// back to now instead of zeroing the protection window.
func (v LedgerUpsert) ProgressAtOr(now int64) int64 {
	if v.Progress > 0 {
		return now
	}
	return 0
}

// ClassifyAbsentHot turns every hot row missing from a complete snapshot into
// its real state. finished is keyed by bvid and comes from the history archive;
// an absent row that is neither finished nor explainable stays removed_external
// so the user can see that something vanished outside this app.
func ClassifyAbsentHot(seen map[string]struct{}, finished map[string]bool, now int64, runID string) (map[string]int, error) {
	db := GetWatchLaterDB()
	counts := map[string]int{}
	if db == nil {
		return counts, fmt.Errorf("watchlater database not available")
	}

	rows, err := db.Query("SELECT bvid FROM watchlater_ledger WHERE state = 'hot'")
	if err != nil {
		return counts, fmt.Errorf("load hot rows: %w", err)
	}
	var absent []string
	for rows.Next() {
		var bvid string
		if rows.Scan(&bvid) == nil {
			if _, ok := seen[bvid]; !ok {
				absent = append(absent, bvid)
			}
		}
	}
	rows.Close()
	if len(absent) == 0 {
		return counts, nil
	}

	for _, bvid := range absent {
		target := LedgerStateRemovedExternal
		reason := "absent_from_complete_snapshot"
		if finished[bvid] {
			target = LedgerStateConsumed
			reason = "finished_before_removal"
		}
		var err error
		if target == LedgerStateConsumed {
			err = MarkLedgerConsumed(bvid, reason, now)
		} else {
			err = markState(db, bvid, target, reason, now)
		}
		if err != nil {
			utils.LogError("Failed to classify absent %s: %v", bvid, err)
			continue
		}
		counts[string(target)]++
		RecordLedgerOp(LedgerOp{
			Ts: now, Bvid: bvid, Action: "classify_absent", Actor: "system",
			Reason: reason, FromState: string(LedgerStateHot), ToState: string(target),
			RunID: runID,
		})
	}
	return counts, nil
}

// LedgerQuery describes one page of the archive list.
type LedgerQuery struct {
	States   []string
	Keyword  string
	OwnerMid int64
	Tid      int
	Pinned   *bool
	Sort     string
	Order    string
	Page     int
	Size     int
}

func escapeLike(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}

var ledgerSortColumns = map[string]string{
	"last_add_at":   "COALESCE(last_add_at, first_seen_at)",
	"first_seen_at": "first_seen_at",
	"last_seen_at":  "last_seen_at",
	"progress_at":   "progress_at",
	"duration":      "duration",
	"priority":      "priority",
	"evict_count":   "evict_count",
	"restore_count": "restore_count",
	"title":         "title",
}

// ListLedger returns one filtered page plus the total matching count.
func ListLedger(q LedgerQuery) ([]WatchLaterLedgerItem, int, error) {
	db := GetWatchLaterDB()
	if db == nil {
		return nil, 0, fmt.Errorf("watchlater database not available")
	}
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.Size <= 0 {
		q.Size = 40
	}
	if q.Size > 200 {
		q.Size = 200
	}

	where := []string{"1=1"}
	args := []interface{}{}
	if len(q.States) > 0 {
		placeholders := make([]string, 0, len(q.States))
		for _, s := range q.States {
			if !IsValidLedgerState(s) {
				continue
			}
			placeholders = append(placeholders, "?")
			args = append(args, s)
		}
		if len(placeholders) > 0 {
			where = append(where, "state IN ("+strings.Join(placeholders, ",")+")")
		}
	}
	if kw := strings.TrimSpace(q.Keyword); kw != "" {
		like := "%" + escapeLike(kw) + "%"
		where = append(where, `(title LIKE ? ESCAPE '\' OR owner_name LIKE ? ESCAPE '\' OR tags LIKE ? ESCAPE '\' OR note LIKE ? ESCAPE '\')`)
		args = append(args, like, like, like, like)
	}
	if q.OwnerMid > 0 {
		where = append(where, "owner_mid = ?")
		args = append(args, q.OwnerMid)
	}
	if q.Tid > 0 {
		where = append(where, "tid = ?")
		args = append(args, q.Tid)
	}
	if q.Pinned != nil {
		where = append(where, "pinned = ?")
		if *q.Pinned {
			args = append(args, 1)
		} else {
			args = append(args, 0)
		}
	}
	condition := strings.Join(where, " AND ")

	var total int
	if err := db.QueryRow("SELECT COUNT(*) FROM watchlater_ledger WHERE "+condition, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count ledger: %w", err)
	}

	col, ok := ledgerSortColumns[q.Sort]
	if !ok {
		col = ledgerSortColumns["last_add_at"]
	}
	dir := "DESC"
	if strings.EqualFold(q.Order, "asc") {
		dir = "ASC"
	}

	queryArgs := append(append([]interface{}{}, args...), q.Size, (q.Page-1)*q.Size)
	rows, err := db.Query(`SELECT `+ledgerSelectColumns+` FROM watchlater_ledger WHERE `+condition+
		` ORDER BY `+col+` `+dir+`, bvid ASC LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("query ledger: %w", err)
	}
	defer rows.Close()
	items := scanLedgerRows(rows)
	for i := range items {
		items[i].Link = "https://www.bilibili.com/video/" + items[i].Bvid
	}
	return items, total, nil
}

const ledgerSelectColumns = `bvid, aid, title, pic, desc, duration, tid, tname, owner_mid, owner_name,
	owner_face, pubdate, first_seen_at, last_seen_at, first_add_at, last_add_at,
	state, state_reason, pinned, priority, tags, note, progress, progress_at, finished,
	restore_count, evict_count, evicted_at, restored_at, consumed_at, updated_at`

func scanLedgerRows(rows *sql.Rows) []WatchLaterLedgerItem {
	items := make([]WatchLaterLedgerItem, 0, 32)
	for rows.Next() {
		var it WatchLaterLedgerItem
		var pinned, finished int
		if err := rows.Scan(&it.Bvid, &it.Aid, &it.Title, &it.Pic, &it.Desc, &it.Duration,
			&it.Tid, &it.Tname, &it.OwnerMid, &it.OwnerName, &it.OwnerFace, &it.Pubdate,
			&it.FirstSeenAt, &it.LastSeenAt, &it.FirstAddAt, &it.LastAddAt,
			&it.State, &it.StateReason, &pinned, &it.Priority, &it.Tags, &it.Note,
			&it.Progress, &it.ProgressAt, &finished, &it.RestoreCount, &it.EvictCount,
			&it.EvictedAt, &it.RestoredAt, &it.ConsumedAt, &it.UpdatedAt); err != nil {
			continue
		}
		it.Pinned = pinned != 0
		it.Finished = finished != 0
		items = append(items, it)
	}
	return items
}

// GetLedgerItem returns one row, or nil when the bvid was never seen.
func GetLedgerItem(bvid string) (*WatchLaterLedgerItem, error) {
	db := GetWatchLaterDB()
	if db == nil {
		return nil, fmt.Errorf("watchlater database not available")
	}
	rows, err := db.Query("SELECT "+ledgerSelectColumns+" FROM watchlater_ledger WHERE bvid = ?", bvid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := scanLedgerRows(rows)
	if len(items) == 0 {
		return nil, nil
	}
	items[0].Link = "https://www.bilibili.com/video/" + items[0].Bvid
	return &items[0], nil
}

func markState(db *sql.DB, bvid string, state LedgerState, reason string, now int64) error {
	_, err := db.Exec("UPDATE watchlater_ledger SET state = ?, state_reason = ?, updated_at = ? WHERE bvid = ?",
		string(state), reason, now, bvid)
	return err
}

func MarkLedgerEvicted(bvid, reason string, now int64) error {
	db := GetWatchLaterDB()
	if db == nil {
		return fmt.Errorf("watchlater database not available")
	}
	_, err := db.Exec(`UPDATE watchlater_ledger SET state = 'cold', state_reason = ?, updated_at = ?,
		evicted_at = ?, evict_count = evict_count + 1 WHERE bvid = ?`, reason, now, now, bvid)
	return err
}

func MarkLedgerRestored(bvid string, now int64) error {
	db := GetWatchLaterDB()
	if db == nil {
		return fmt.Errorf("watchlater database not available")
	}
	_, err := db.Exec(`UPDATE watchlater_ledger SET state = 'hot', state_reason = 'restored',
		updated_at = ?, restored_at = ?, restore_count = restore_count + 1, last_add_at = ? WHERE bvid = ?`,
		now, now, now, bvid)
	return err
}

func MarkLedgerConsumed(bvid, reason string, now int64) error {
	db := GetWatchLaterDB()
	if db == nil {
		return fmt.Errorf("watchlater database not available")
	}
	_, err := db.Exec(`UPDATE watchlater_ledger SET state = 'consumed', state_reason = ?,
		updated_at = ?, consumed_at = ?, finished = 1 WHERE bvid = ?`, reason, now, now, bvid)
	return err
}

func MarkLedgerDropped(bvid, reason string, now int64) error {
	db := GetWatchLaterDB()
	if db == nil {
		return fmt.Errorf("watchlater database not available")
	}
	return markState(db, bvid, LedgerStateDropped, reason, now)
}

func MarkLedgerUnavailable(bvid, reason string, now int64) error {
	db := GetWatchLaterDB()
	if db == nil {
		return fmt.Errorf("watchlater database not available")
	}
	return markState(db, bvid, LedgerStateUnavailable, reason, now)
}

func SetLedgerPinned(bvid string, pinned bool, priority int, now int64) error {
	db := GetWatchLaterDB()
	if db == nil {
		return fmt.Errorf("watchlater database not available")
	}
	p := 0
	if pinned {
		p = 1
	}
	_, err := db.Exec("UPDATE watchlater_ledger SET pinned = ?, priority = ?, updated_at = ? WHERE bvid = ?",
		p, priority, now, bvid)
	return err
}

func SetLedgerMeta(bvid, tags, note string, now int64) error {
	db := GetWatchLaterDB()
	if db == nil {
		return fmt.Errorf("watchlater database not available")
	}
	_, err := db.Exec("UPDATE watchlater_ledger SET tags = ?, note = ?, updated_at = ? WHERE bvid = ?",
		tags, note, now, bvid)
	return err
}

// LedgerCounts returns the number of rows per state.
func LedgerCounts() (map[string]int, error) {
	out := map[string]int{}
	db := GetWatchLaterDB()
	if db == nil {
		return out, fmt.Errorf("watchlater database not available")
	}
	rows, err := db.Query("SELECT state, COUNT(*) FROM watchlater_ledger GROUP BY state")
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var state string
		var n int
		if rows.Scan(&state, &n) == nil {
			out[state] = n
		}
	}
	return out, nil
}

func LedgerHotCount() (int, error) {
	db := GetWatchLaterDB()
	if db == nil {
		return 0, fmt.Errorf("watchlater database not available")
	}
	var n int
	err := db.QueryRow("SELECT COUNT(*) FROM watchlater_ledger WHERE state = 'hot'").Scan(&n)
	return n, err
}

// EvictionCandidates returns hot rows eligible to leave the official list,
// ordered so that finished videos go first, then partially watched ones, then
// the lowest manual priority and the oldest additions.
func EvictionCandidates(now int64, graceSeconds, activeSeconds, limit int) ([]WatchLaterLedgerItem, error) {
	db := GetWatchLaterDB()
	if db == nil {
		return nil, fmt.Errorf("watchlater database not available")
	}
	if limit <= 0 {
		return nil, nil
	}
	rows, err := db.Query(`SELECT `+ledgerSelectColumns+` FROM watchlater_ledger
		WHERE state = 'hot' AND pinned = 0
		  AND COALESCE(last_add_at, first_seen_at) <= ?
		  AND COALESCE(progress_at, 0) <= ?
		ORDER BY (finished = 1) DESC, (progress > 0) DESC, priority ASC,
		         COALESCE(last_add_at, first_seen_at) ASC, duration ASC, bvid ASC
		LIMIT ?`, now-int64(graceSeconds), now-int64(activeSeconds), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := scanLedgerRows(rows)
	for i := range items {
		items[i].Link = "https://www.bilibili.com/video/" + items[i].Bvid
	}
	return items, nil
}

// CountEvictionsSince counts successful evictions after ts, used by the daily
// cap that keeps a misconfigured engine from draining the list in one run.
func CountEvictionsSince(ts int64) (int, error) {
	db := GetWatchLaterDB()
	if db == nil {
		return 0, fmt.Errorf("watchlater database not available")
	}
	var n int
	err := db.QueryRow(`SELECT COUNT(*) FROM watchlater_ops
		WHERE action = 'evict' AND remote_ok = 1 AND ts >= ?`, ts).Scan(&n)
	return n, err
}

// LedgerOp is one audit row. It is written for every state change so the user
// can always answer "why did this video leave my list".
type LedgerOp struct {
	Ts         int64  `json:"ts"`
	Bvid       string `json:"bvid"`
	Action     string `json:"action"`
	Actor      string `json:"actor"`
	Reason     string `json:"reason"`
	FromState  string `json:"from_state"`
	ToState    string `json:"to_state"`
	RemoteOK   int    `json:"remote_ok"`
	RemoteCode int    `json:"remote_code"`
	Detail     string `json:"detail"`
	RunID      string `json:"run_id"`
}

func RecordLedgerOp(op LedgerOp) error {
	db := GetWatchLaterDB()
	if db == nil {
		return fmt.Errorf("watchlater database not available")
	}
	if op.Ts == 0 {
		op.Ts = time.Now().Unix()
	}
	if op.Actor == "" {
		op.Actor = "system"
	}
	_, err := db.Exec(`INSERT INTO watchlater_ops
		(ts, bvid, action, actor, reason, from_state, to_state, remote_ok, remote_code, detail, run_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		op.Ts, op.Bvid, op.Action, op.Actor, op.Reason, op.FromState, op.ToState,
		op.RemoteOK, op.RemoteCode, op.Detail, op.RunID)
	return err
}

func LedgerOpsForBvid(bvid string, limit int) ([]LedgerOp, error) {
	db := GetWatchLaterDB()
	ops := []LedgerOp{}
	if db == nil {
		return ops, fmt.Errorf("watchlater database not available")
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := db.Query(`SELECT ts, bvid, action, actor, reason, from_state, to_state,
		remote_ok, remote_code, detail, run_id FROM watchlater_ops
		WHERE bvid = ? ORDER BY ts DESC, id DESC LIMIT ?`, bvid, limit)
	if err != nil {
		return ops, err
	}
	defer rows.Close()
	for rows.Next() {
		var op LedgerOp
		if rows.Scan(&op.Ts, &op.Bvid, &op.Action, &op.Actor, &op.Reason, &op.FromState,
			&op.ToState, &op.RemoteOK, &op.RemoteCode, &op.Detail, &op.RunID) == nil {
			ops = append(ops, op)
		}
	}
	return ops, nil
}

// SyncRun records one snapshot ingestion. complete=0 marks a truncated list,
// which is the signal that absence must not be interpreted as removal.
type SyncRun struct {
	ID          string
	StartedAt   int64
	FinishedAt  int64
	RemoteCount int
	ListLen     int
	Complete    bool
	Added       int
	Updated     int
	Consumed    int
	Removed     int
	Evicted     int
	Err         string
}

func StartSyncRun(now int64, remoteCount, listLen int, complete bool) (string, error) {
	db := GetWatchLaterDB()
	if db == nil {
		return "", fmt.Errorf("watchlater database not available")
	}
	id := fmt.Sprintf("run_%d", time.Now().UnixNano())
	c := 0
	if complete {
		c = 1
	}
	_, err := db.Exec(`INSERT INTO watchlater_sync_runs
		(id, started_at, remote_count, list_len, complete) VALUES (?, ?, ?, ?, ?)`,
		id, now, remoteCount, listLen, c)
	if err == nil {
		// Page loads also ingest a snapshot, so keep the history bounded.
		_, _ = db.Exec(`DELETE FROM watchlater_sync_runs WHERE id NOT IN (
			SELECT id FROM watchlater_sync_runs ORDER BY started_at DESC LIMIT 200)`)
	}
	return id, err
}

func FinishSyncRun(id string, now int64, added, updated, consumed, removed, evicted int, errMsg string) error {
	db := GetWatchLaterDB()
	if db == nil {
		return fmt.Errorf("watchlater database not available")
	}
	_, err := db.Exec(`UPDATE watchlater_sync_runs SET finished_at = ?, added = ?, updated = ?,
		consumed = ?, removed = ?, evicted = ?, error = ? WHERE id = ?`,
		now, added, updated, consumed, removed, evicted, errMsg, id)
	return err
}

func RecentSyncRuns(limit int) ([]SyncRun, error) {
	db := GetWatchLaterDB()
	runs := []SyncRun{}
	if db == nil {
		return runs, fmt.Errorf("watchlater database not available")
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := db.Query(`SELECT id, started_at, finished_at, remote_count, list_len, complete,
		added, updated, consumed, removed, evicted, error FROM watchlater_sync_runs
		ORDER BY started_at DESC LIMIT ?`, limit)
	if err != nil {
		return runs, err
	}
	defer rows.Close()
	for rows.Next() {
		var r SyncRun
		var complete int
		if rows.Scan(&r.ID, &r.StartedAt, &r.FinishedAt, &r.RemoteCount, &r.ListLen, &complete,
			&r.Added, &r.Updated, &r.Consumed, &r.Removed, &r.Evicted, &r.Err) == nil {
			r.Complete = complete != 0
			runs = append(runs, r)
		}
	}
	return runs, nil
}

// UpsertWatchLaterMirror writes a single row into the legacy mirror table
// without pruning, for the moment a restore puts an item back into the hot list.
func UpsertWatchLaterMirror(v WatchLaterVideo) error {
	db := GetWatchLaterDB()
	if db == nil {
		return fmt.Errorf("watchlater database not available")
	}
	_, err := db.Exec(`INSERT INTO watchlater_videos
		(bvid, aid, title, pic, desc, duration, tid, tname, owner_name, owner_mid, owner_face,
		 add_at, pubdate, view, danmaku, link, fetch_time)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(bvid) DO UPDATE SET
			aid=excluded.aid, title=excluded.title, pic=excluded.pic, desc=excluded.desc,
			duration=excluded.duration, tid=excluded.tid, tname=excluded.tname,
			owner_name=excluded.owner_name, owner_mid=excluded.owner_mid, owner_face=excluded.owner_face,
			add_at=excluded.add_at, pubdate=excluded.pubdate, view=excluded.view,
			danmaku=excluded.danmaku, link=excluded.link, fetch_time=excluded.fetch_time`,
		v.Bvid, v.Aid, v.Title, v.Pic, v.Desc, v.Duration, v.Tid, v.Tname,
		v.OwnerName, v.OwnerMid, v.OwnerFace, v.AddAt, v.Pubdate, v.View, v.Danmaku, v.Link, time.Now().Unix())
	return err
}

// InsertLedgerItem adds a row discovered outside the official snapshot, such as
// a pasted URL. It never overwrites an existing row: state stays as it was.
func InsertLedgerItem(u LedgerUpsert, state LedgerState, reason string, now int64) (bool, error) {
	db := GetWatchLaterDB()
	if db == nil {
		return false, fmt.Errorf("watchlater database not available")
	}
	if u.Bvid == "" {
		return false, fmt.Errorf("bvid is empty")
	}
	firstAdd := u.AddAt
	if firstAdd <= 0 {
		firstAdd = now
	}
	progressAt := int64(0)
	if u.Progress > 0 {
		progressAt = now
	}
	finished := 0
	if u.Duration > 0 && u.Progress >= u.Duration {
		finished = 1
	}
	res, err := db.Exec(`INSERT INTO watchlater_ledger
		(bvid, aid, title, pic, desc, duration, tid, tname, owner_mid, owner_name, owner_face,
		 pubdate, first_seen_at, last_seen_at, first_add_at, last_add_at,
		 state, state_reason, progress, progress_at, finished, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(bvid) DO NOTHING`,
		u.Bvid, u.Aid, u.Title, u.Pic, u.Desc, u.Duration, u.Tid, u.Tname, u.OwnerMid,
		u.OwnerName, u.OwnerFace, u.Pubdate, now, firstAdd, firstAdd,
		string(state), reason, u.Progress, progressAt, finished, now)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// HotLedgerBvids lists the bvids currently marked hot, used to compute which
// rows a snapshot did not contain.
func HotLedgerBvids() ([]string, error) {
	db := GetWatchLaterDB()
	if db == nil {
		return nil, fmt.Errorf("watchlater database not available")
	}
	rows, err := db.Query("SELECT bvid FROM watchlater_ledger WHERE state = 'hot'")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]string, 0, 512)
	for rows.Next() {
		var bvid string
		if rows.Scan(&bvid) == nil {
			out = append(out, bvid)
		}
	}
	return out, nil
}

// FinishedHotItems returns hot rows already watched to the end. They are the
// first thing the engine removes, because they no longer need a slot. Rows
// added or restored after `before` are protected: a user who deliberately puts
// a watched video back wants to see it in the list, not have it consumed again.
func FinishedHotItems(limit int, before int64) ([]WatchLaterLedgerItem, error) {
	db := GetWatchLaterDB()
	if db == nil {
		return nil, fmt.Errorf("watchlater database not available")
	}
	if limit <= 0 {
		return nil, nil
	}
	rows, err := db.Query(`SELECT `+ledgerSelectColumns+` FROM watchlater_ledger
		WHERE state = 'hot' AND finished = 1 AND pinned = 0 AND COALESCE(last_add_at, 0) <= ?
		ORDER BY COALESCE(last_add_at, first_seen_at) ASC, bvid ASC LIMIT ?`, before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := scanLedgerRows(rows)
	for i := range items {
		items[i].Link = "https://www.bilibili.com/video/" + items[i].Bvid
	}
	return items, nil
}
