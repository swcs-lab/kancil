package model

import "time"

// MemoryBank represents a Hindsight-style isolated memory bank.
type MemoryBank struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:128;uniqueIndex;not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Mission     string    `gorm:"type:text" json:"mission"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName sets the SQLite table name.
func (MemoryBank) TableName() string {
	return "memory_banks"
}

// MemoryItem stores a retained memory fact, experience, opinion, or observation.
type MemoryItem struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	BankID       uint      `gorm:"not null;index" json:"bank_id"`
	Content      string    `gorm:"type:text;not null" json:"content"`
	Kind         string    `gorm:"size:32;not null;default:'world'" json:"kind"` // world | experience | opinion | observation
	Tags         string    `gorm:"size:512" json:"tags"`
	Context      string    `gorm:"type:text" json:"context"`
	VectorSynced bool      `gorm:"not null;default:false" json:"vector_synced"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TableName sets the SQLite table name.
func (MemoryItem) TableName() string {
	return "memories"
}

// MemoryMentalModel stores synthesized summaries for recurring topics in a bank.
type MemoryMentalModel struct {
	ID              uint       `gorm:"primaryKey" json:"id"`
	BankID          uint       `gorm:"not null;index" json:"bank_id"`
	Name            string     `gorm:"size:128;not null" json:"name"`
	SourceQuery     string     `gorm:"type:text" json:"source_query"`
	Content         string     `gorm:"type:text" json:"content"`
	LastRefreshedAt *time.Time `json:"last_refreshed_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// TableName sets the SQLite table name.
func (MemoryMentalModel) TableName() string {
	return "memory_mental_models"
}

// MemoryDirective stores hard behavioral rules applied to a memory bank.
type MemoryDirective struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	BankID    uint      `gorm:"not null;index" json:"bank_id"`
	Name      string    `gorm:"size:128;not null" json:"name"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	Priority  int       `gorm:"not null;default:0" json:"priority"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName sets the SQLite table name.
func (MemoryDirective) TableName() string {
	return "memory_directives"
}

// CreateBankRequest creates a memory bank.
type CreateBankRequest struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description"`
	Mission     string `json:"mission"`
}

// RetainMemoryRequest retains a new memory item in a bank.
type RetainMemoryRequest struct {
	BankID  uint   `json:"bank_id"`
	Content string `json:"content" validate:"required"`
	Kind    string `json:"kind"`
	Tags    string `json:"tags"`
	Context string `json:"context"`
}

// RecallMemoryRequest searches memories semantically or by keyword.
type RecallMemoryRequest struct {
	BankID uint   `json:"bank_id"`
	Query  string `json:"query" validate:"required"`
	Limit  int    `json:"limit"`
}

// CreateMentalModelRequest creates a mental model in a bank.
type CreateMentalModelRequest struct {
	BankID      uint   `json:"bank_id"`
	Name        string `json:"name" validate:"required"`
	SourceQuery string `json:"source_query"`
	Content     string `json:"content"`
}

// CreateDirectiveRequest creates a directive in a bank.
type CreateDirectiveRequest struct {
	BankID   uint   `json:"bank_id"`
	Name     string `json:"name" validate:"required"`
	Content  string `json:"content" validate:"required"`
	Priority int    `json:"priority"`
}
