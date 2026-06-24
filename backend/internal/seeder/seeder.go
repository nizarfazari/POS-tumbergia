package seeder

import (
	"context"
	"fmt"
	"time"

	"be-pos/internal/database"
	"be-pos/internal/models"
	"be-pos/internal/utils"
)

// SeedAll seeds all default data idempotently.
func SeedAll(ctx context.Context) error {
	if err := seedUsers(ctx); err != nil {
		return fmt.Errorf("seed users failed: %w", err)
	}
	if err := seedCategoriesAndMenuItems(ctx); err != nil {
		return fmt.Errorf("seed categories/menu items failed: %w", err)
	}
	if err := seedTables(ctx); err != nil {
		return fmt.Errorf("seed tables failed: %w", err)
	}
	if err := seedSettings(ctx); err != nil {
		return fmt.Errorf("seed settings failed: %w", err)
	}
	if err := seedTransactionsAndCash(ctx); err != nil {
		return fmt.Errorf("seed transactions/cash failed: %w", err)
	}
	return nil
}

func seedUsers(ctx context.Context) error {
	var count int64
	if err := database.DB.WithContext(ctx).Model(&models.User{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	hashed, err := utils.HashPassword("admin123")
	if err != nil {
		return err
	}

	user := models.User{
		Name:     "Administrator",
		Email:    "admin@pos.local",
		Password: hashed,
	}
	if err := database.DB.WithContext(ctx).Create(&user).Error; err != nil {
		return err
	}
	fmt.Println("Default user seeded")
	return nil
}

func seedCategoriesAndMenuItems(ctx context.Context) error {
	var catCount int64
	if err := database.DB.WithContext(ctx).Model(&models.Category{}).Count(&catCount).Error; err != nil {
		return err
	}

	categoryNames := []string{"Main Course", "Appetizers", "Desserts", "Beverages"}
	categoryMap := make(map[string]uint)

	if catCount == 0 {
		for _, name := range categoryNames {
			cat := models.Category{Name: name}
			if err := database.DB.WithContext(ctx).Create(&cat).Error; err != nil {
				return err
			}
			categoryMap[name] = cat.ID
		}
		fmt.Println("Default categories seeded")
	} else {
		var existing []models.Category
		if err := database.DB.WithContext(ctx).Find(&existing).Error; err != nil {
			return err
		}
		for _, cat := range existing {
			categoryMap[cat.Name] = cat.ID
		}
	}

	var menuCount int64
	if err := database.DB.WithContext(ctx).Model(&models.MenuItem{}).Count(&menuCount).Error; err != nil {
		return err
	}
	if menuCount > 0 {
		return nil
	}

	menuItems := []models.MenuItem{
		{Name: "Nasi Goreng Spesial", CategoryID: categoryMap["Main Course"], Price: 45000, Image: "https://placehold.co/400x300/orange/white?text=Nasi+Goreng", Status: "Available", IsFavorite: true},
		{Name: "Mie Goreng Seafood", CategoryID: categoryMap["Main Course"], Price: 52000, Image: "https://placehold.co/400x300/orange/white?text=Mie+Goreng", Status: "Available", IsFavorite: false},
		{Name: "Ayam Bakar Taliwang", CategoryID: categoryMap["Main Course"], Price: 65000, Image: "https://placehold.co/400x300/orange/white?text=Ayam+Bakar", Status: "Available", IsFavorite: true},
		{Name: "Sate Ayam Madura", CategoryID: categoryMap["Main Course"], Price: 38000, Image: "https://placehold.co/400x300/orange/white?text=Sate+Ayam", Status: "Available", IsFavorite: false},
		{Name: "Spring Rolls", CategoryID: categoryMap["Appetizers"], Price: 25000, Image: "https://placehold.co/400x300/green/white?text=Spring+Rolls", Status: "Available", IsFavorite: false},
		{Name: "Carpaccio Salmon", CategoryID: categoryMap["Appetizers"], Price: 58000, Image: "https://placehold.co/400x300/green/white?text=Salmon", Status: "Available", IsFavorite: true},
		{Name: "Bruschetta", CategoryID: categoryMap["Appetizers"], Price: 32000, Image: "https://placehold.co/400x300/green/white?text=Bruschetta", Status: "Out of Stock", IsFavorite: false},
		{Name: "Es Krim Coklat", CategoryID: categoryMap["Desserts"], Price: 22000, Image: "https://placehold.co/400x300/pink/white?text=Es+Krim", Status: "Available", IsFavorite: false},
		{Name: "Panna Cotta", CategoryID: categoryMap["Desserts"], Price: 35000, Image: "https://placehold.co/400x300/pink/white?text=Panna+Cotta", Status: "Available", IsFavorite: true},
		{Name: "Es Teh Manis", CategoryID: categoryMap["Beverages"], Price: 12000, Image: "https://placehold.co/400x300/blue/white?text=Es+Teh", Status: "Available", IsFavorite: false},
		{Name: "Kopi Susu", CategoryID: categoryMap["Beverages"], Price: 18000, Image: "https://placehold.co/400x300/blue/white?text=Kopi+Susu", Status: "Available", IsFavorite: true},
		{Name: "Jus Alpukat", CategoryID: categoryMap["Beverages"], Price: 25000, Image: "https://placehold.co/400x300/blue/white?text=Jus+Alpukat", Status: "Available", IsFavorite: false},
	}

	for _, item := range menuItems {
		if err := database.DB.WithContext(ctx).Create(&item).Error; err != nil {
			return err
		}
	}
	fmt.Println("Default menu items seeded")
	return nil
}

func seedTables(ctx context.Context) error {
	var count int64
	if err := database.DB.WithContext(ctx).Model(&models.Table{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	tables := []struct {
		id     string
		seats  int
		status string
		order  *string
	}{
		{"T-01", 4, "Occupied", strPtr("#1004")},
		{"T-02", 2, "Occupied", strPtr("#1002")},
		{"T-03", 6, "Free", nil},
		{"T-04", 4, "Free", nil},
		{"T-05", 2, "Occupied", strPtr("#1001")},
		{"T-06", 8, "Reserved", nil},
		{"T-07", 4, "Free", nil},
		{"T-08", 2, "Occupied", strPtr("#1003")},
		{"T-09", 4, "Free", nil},
		{"T-10", 6, "Reserved", nil},
		{"T-11", 2, "Free", nil},
		{"T-12", 4, "Occupied", strPtr("#1005")},
	}

	for _, t := range tables {
		table := models.Table{
			TableID: t.id,
			Seats:   t.seats,
			Status:  t.status,
			OrderID: t.order,
		}
		if err := database.DB.WithContext(ctx).Create(&table).Error; err != nil {
			return err
		}
	}
	fmt.Println("Default tables seeded")
	return nil
}

func seedSettings(ctx context.Context) error {
	defaults := map[string]string{
		"restaurant_name":  "Tumbergia Bistro",
		"currency":         "IDR (Rp)",
		"tax_rate":         "10%",
		"email_alerts":     "Enabled",
		"sms_alerts":       "Disabled",
		"low_stock_alerts": "Enabled",
		"payment_gateway":  "Midtrans",
		"printer":          "Connected",
		"pos_terminal":     "Connected",
	}

	for key, value := range defaults {
		var count int64
		if err := database.DB.WithContext(ctx).Model(&models.Setting{}).Where("`key` = ?", key).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		setting := models.Setting{Key: key, Value: value}
		if err := database.DB.WithContext(ctx).Create(&setting).Error; err != nil {
			return err
		}
	}
	fmt.Println("Default settings seeded")
	return nil
}

func seedTransactionsAndCash(ctx context.Context) error {
	var txnCount int64
	if err := database.DB.WithContext(ctx).Model(&models.Transaction{}).Count(&txnCount).Error; err != nil {
		return err
	}
	if txnCount > 0 {
		return nil
	}

	// Fetch some menu items for transaction items
	var menuItems []models.MenuItem
	if err := database.DB.WithContext(ctx).Limit(4).Find(&menuItems).Error; err != nil {
		return err
	}
	if len(menuItems) == 0 {
		return nil
	}

	now := time.Now()
	today := now.Format("2006-01-02")

	transactions := []models.Transaction{
		{
			TransactionID: "TXN-202506200001",
			Total:         97000,
			PaymentMethod: "cash",
			Status:        "complete",
			TableNumber:   "T-01",
			CustomerName:  "Pelanggan-01",
			Timestamp:     now.Add(-24 * time.Hour),
			Date:          now.Add(-24 * time.Hour).Format("2006-01-02"),
		},
		{
			TransactionID: "TXN-202506200002",
			Total:         134000,
			PaymentMethod: "qris",
			Status:        "complete",
			TableNumber:   "T-03",
			CustomerName:  "Budi Santoso",
			Timestamp:     now.Add(-20 * time.Hour),
			Date:          now.Add(-24 * time.Hour).Format("2006-01-02"),
		},
		{
			TransactionID: "TXN-202506210001",
			Total:         67000,
			PaymentMethod: "cash",
			Status:        "waiting",
			TableNumber:   "T-05",
			CustomerName:  "Pelanggan-02",
			Timestamp:     now.Add(-4 * time.Hour),
			Date:          today,
		},
	}

	for i := range transactions {
		if err := database.DB.WithContext(ctx).Create(&transactions[i]).Error; err != nil {
			return err
		}
	}

	// Seed transaction items
	items := []models.TransactionItem{
		{TransactionID: transactions[0].ID, MenuItemID: menuItems[0].ID, Name: menuItems[0].Name, Price: menuItems[0].Price, Quantity: 1},
		{TransactionID: transactions[0].ID, MenuItemID: menuItems[1].ID, Name: menuItems[1].Name, Price: menuItems[1].Price, Quantity: 1},
		{TransactionID: transactions[1].ID, MenuItemID: menuItems[2].ID, Name: menuItems[2].Name, Price: menuItems[2].Price, Quantity: 2},
		{TransactionID: transactions[2].ID, MenuItemID: menuItems[0].ID, Name: menuItems[0].Name, Price: menuItems[0].Price, Quantity: 1},
		{TransactionID: transactions[2].ID, MenuItemID: menuItems[3].ID, Name: menuItems[3].Name, Price: menuItems[3].Price, Quantity: 1},
	}

	for _, item := range items {
		if err := database.DB.WithContext(ctx).Create(&item).Error; err != nil {
			return err
		}
	}

	// Seed cash record for today
	var cashCount int64
	if err := database.DB.WithContext(ctx).Model(&models.CashRecord{}).Where("`date` = ?", today).Count(&cashCount).Error; err != nil {
		return err
	}
	if cashCount == 0 {
		opening := 500000
		closing := 567000
		actual := 567000
		cashRecord := models.CashRecord{
			Date:        today,
			OpeningCash: opening,
			ClosingCash: &closing,
			ActualCash:  &actual,
		}
		if err := database.DB.WithContext(ctx).Create(&cashRecord).Error; err != nil {
			return err
		}
	}

	fmt.Println("Default transactions and cash records seeded")
	return nil
}

func strPtr(s string) *string {
	return &s
}
