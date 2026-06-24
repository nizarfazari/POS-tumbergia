package models

// MenuItem represents a product on the menu.
type MenuItem struct {
	ID         uint     `gorm:"primaryKey" json:"id"`
	Name       string   `gorm:"not null" json:"name"`
	CategoryID uint     `gorm:"not null" json:"category_id"`
	Category   Category `json:"category,omitempty"`
	Price      int      `gorm:"not null" json:"price"` // in Rupiah
	Image      string   `gorm:"size:512" json:"image"`
	Status     string   `gorm:"default:'Available'" json:"status"` // Available | Out of Stock
	IsFavorite bool     `gorm:"default:false" json:"is_favorite"`
}
