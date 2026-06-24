package models

// Category represents a menu category.
type Category struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	Name      string     `gorm:"uniqueIndex;not null;size:255" json:"name"`
	MenuItems []MenuItem `json:"menu_items,omitempty"`
}
