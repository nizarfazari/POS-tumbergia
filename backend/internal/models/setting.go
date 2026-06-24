package models

// Setting represents a system configuration key-value pair.
type Setting struct {
	ID    uint   `gorm:"primaryKey" json:"id"`
	Key   string `gorm:"uniqueIndex;not null;size:255" json:"key"`
	Value string `gorm:"not null;size:255" json:"value"`
}
