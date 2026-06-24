package models

// Table represents a restaurant table.
type Table struct {
	ID      uint    `gorm:"primaryKey" json:"id"`
	TableID string  `gorm:"uniqueIndex;not null;size:255" json:"table_id"` // e.g., T-01
	Seats   int     `gorm:"not null" json:"seats"`
	Status  string  `gorm:"default:'Free';size:255" json:"status"` // Free | Occupied | Reserved
	OrderID *string `json:"order_id,omitempty"` // nullable
}
