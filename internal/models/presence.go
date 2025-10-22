package models

import "time"

type GeoLocation struct {
	Lat     float64 `json:"lat"`
	Lng     float64 `json:"lng"`
	Geohash string  `json:"geohash"`
}

type TimeRange struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

type PresenceSnapshot struct {
	UserID         string      `firestore:"user_id" json:"user_id"`
	CalendarID     string      `firestore:"calendar_id" json:"calendar_id"`
	EventID        string      `firestore:"event_id" json:"event_id"`
	WhenTS         time.Time   `firestore:"when_ts" json:"when_ts"`
	LocalTZ        string      `firestore:"local_tz" json:"local_tz"`
	LocalTimeRange TimeRange   `firestore:"local_time_range" json:"local_time_range"`
	Location       GeoLocation `firestore:"location" json:"location"`
	ActivityTag    string      `firestore:"activity_tag" json:"activity_tag"`
	Confidence     float64     `firestore:"confidence" json:"confidence"`
	Source         string      `firestore:"source" json:"source"`
	UpdatedAt      time.Time   `firestore:"updated_at" json:"updated_at"`
}

type PresenceHistoryEntry struct {
	PresenceSnapshot
	CreatedAt time.Time `firestore:"created_at" json:"created_at"`
	DedupeKey string    `firestore:"dedupe_key" json:"dedupe_key"`
}

type PresenceUpsertRequest struct {
	WhenTS         string      `json:"when_ts" binding:"required"`
	LocalTZ        string      `json:"local_tz" binding:"required"`
	LocalTimeRange TimeRange   `json:"local_time_range"`
	Location       GeoLocation `json:"location"`
	ActivityTag    string      `json:"activity_tag" binding:"required"`
	CalendarID     string      `json:"calendar_id"`
	EventID        string      `json:"event_id"`
	Confidence     *float64    `json:"confidence"`
	Source         string      `json:"source"`
}

type PresenceHistoryQuery struct {
	Since string `form:"since"`
	Limit int    `form:"limit"`
}
