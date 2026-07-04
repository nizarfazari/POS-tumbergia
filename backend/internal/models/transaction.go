package models

import "time"

// Transaction represents a POS transaction / order.
type Transaction struct {
	ID            uint              `gorm:"primaryKey" json:"id"`
	TransactionID string            `gorm:"uniqueIndex;not null;size:255" json:"transaction_id"` // e.g., TBG-XXXXXX
	Total         int               `gorm:"not null" json:"total"`
	PaymentMethod string            `gorm:"size:255" json:"payment_method"`     // cash | qris (empty until completed)
	Status        string            `gorm:"not null;size:255;default:waiting" json:"status"` // waiting | completed
	TableID       *uint             `json:"table_id,omitempty"`          // FK → Table.ID
	Table         *Table            `gorm:"foreignKey:TableID" json:"table,omitempty"`
	TableNumber   string            `gorm:"not null;size:255" json:"table_number"`
	CustomerName  string            `gorm:"not null;size:255" json:"customer_name"`
	Items         []TransactionItem `json:"items"`
	Timestamp     time.Time         `json:"timestamp"`
	Date          string            `gorm:"not null;size:255" json:"date"` // YYYY-MM-DD
}

// TransactionItem represents an item within a transaction.
type TransactionItem struct {
	ID            uint     `gorm:"primaryKey" json:"id"`
	TransactionID uint     `gorm:"not null" json:"transaction_id"`
	MenuItemID    uint     `gorm:"not null" json:"menu_item_id"`
	MenuItem      MenuItem `json:"menu_item,omitempty"`
	Name          string   `gorm:"not null;size:255" json:"name"`  // snapshot
	Price         int      `gorm:"not null" json:"price"` // snapshot
	Quantity      int      `gorm:"not null" json:"quantity"`
}
