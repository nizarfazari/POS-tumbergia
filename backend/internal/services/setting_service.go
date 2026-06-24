package services

import (
	"context"
	"fmt"

	"be-pos/internal/database"
	"be-pos/internal/models"
)

// SettingService handles system settings business logic.
type SettingService struct{}

// NewSettingService creates a new SettingService.
func NewSettingService() *SettingService {
	return &SettingService{}
}

// GetAll returns all settings.
func (s *SettingService) GetAll(ctx context.Context) ([]models.Setting, error) {
	var settings []models.Setting
	if err := database.DB.WithContext(ctx).Find(&settings).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch settings: %w", err)
	}
	return settings, nil
}

// GetByKey returns a setting by key.
func (s *SettingService) GetByKey(ctx context.Context, key string) (*models.Setting, error) {
	var setting models.Setting
	if err := database.DB.WithContext(ctx).Where("`key` = ?", key).First(&setting).Error; err != nil {
		return nil, fmt.Errorf("setting not found")
	}
	return &setting, nil
}

// Upsert creates or updates a setting.
func (s *SettingService) Upsert(ctx context.Context, key, value string) (*models.Setting, error) {
	var setting models.Setting
	err := database.DB.WithContext(ctx).Where("`key` = ?", key).First(&setting).Error
	if err != nil {
		setting = models.Setting{Key: key, Value: value}
		if err := database.DB.WithContext(ctx).Create(&setting).Error; err != nil {
			return nil, fmt.Errorf("failed to create setting: %w", err)
		}
		return &setting, nil
	}

	setting.Value = value
	if err := database.DB.WithContext(ctx).Save(&setting).Error; err != nil {
		return nil, fmt.Errorf("failed to update setting: %w", err)
	}
	return &setting, nil
}

// Delete removes a setting.
func (s *SettingService) Delete(ctx context.Context, key string) error {
	if err := database.DB.WithContext(ctx).Where("`key` = ?", key).Delete(&models.Setting{}).Error; err != nil {
		return fmt.Errorf("failed to delete setting: %w", err)
	}
	return nil
}


