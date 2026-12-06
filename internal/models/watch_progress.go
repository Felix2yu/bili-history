package models

// WatchProgress is the compact view of a video's viewing state used by external
// clients (for example the 满屏 macOS player) to decorate video covers.
type WatchProgress struct {
	Bvid     string `json:"bvid"`
	Watched  bool   `json:"watched"`
	Progress int    `json:"progress"` // seconds already watched; -1 is normalized to duration
	Duration int    `json:"duration"` // seconds, 0 when the history row has none
	Finished bool   `json:"finished"`
	ViewAt   int64  `json:"view_at"`
}

// WatchSyncPage is the aggregate answer to "what have I watched". One entry per
// bvid carrying only the fields a cover needs, so a full sync is a single small
// request instead of hundreds of archive pages.
type WatchSyncPage struct {
	Records  []WatchProgress `json:"records"`
	Next     int64           `json:"next"`      // 0 when the incremental scan reached the end
	HasMore  bool            `json:"has_more"`
	ServerAt int64           `json:"server_at"` // newest view_at seen, usable as the next since cursor
}
