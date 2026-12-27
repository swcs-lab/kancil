package model

import "time"

// Setting stores key-value configuration in SQLite (including onboarding state, persona, and password hash).
type Setting struct {
	Key       string    `gorm:"primaryKey;size:100" json:"key"`
	Value     string    `gorm:"type:text;not null" json:"value"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName sets the SQLite table name.
func (Setting) TableName() string {
	return "settings"
}
