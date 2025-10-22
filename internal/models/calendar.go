package models

import "time"

type CalendarHead struct {
	UserID     string         `firestore:"user_id" json:"user_id"`
	CalendarID string         `firestore:"calendar_id" json:"calendar_id"`
	Version    int64          `firestore:"version" json:"version"`
	Content    map[string]any `firestore:"content" json:"content"`
	CreatedAt  time.Time      `firestore:"created_at" json:"created_at"`
	UpdatedAt  time.Time      `firestore:"updated_at" json:"updated_at"`
	UniqueID   string         `firestore:"unique_id" json:"unique_id"`
}

type CalendarVersion struct {
	CalendarHead
}

type CalendarUpsertRequest struct {
	Content map[string]any `json:"content" binding:"required"`
}
