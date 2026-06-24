package models

// CashRecord represents a daily cash management record.
type CashRecord struct {
	ID          uint    `gorm:"primaryKey" json:"id"`
	Date        string  `gorm:"uniqueIndex;not null;size:255" json:"date"` // YYYY-MM-DD
	OpeningCash int     `gorm:"not null" json:"opening_cash"`
	ClosingCash *int    `json:"closing_cash,omitempty"` // nullable
	ActualCash  *int    `json:"actual_cash,omitempty"`  // nullable
}
