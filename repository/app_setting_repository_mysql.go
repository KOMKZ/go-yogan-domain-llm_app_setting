package repository

import (
	"context"
	"errors"

	"github.com/KOMKZ/go-yogan-domain-llm_app_setting/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// AppSettingMySQLRepository implements AppSettingRepository with MySQL/GORM.
type AppSettingMySQLRepository struct {
	db *gorm.DB
}

// NewAppSettingMySQLRepository constructs a MySQL-backed repository.
func NewAppSettingMySQLRepository(db *gorm.DB) *AppSettingMySQLRepository {
	return &AppSettingMySQLRepository{db: db}
}

func (r *AppSettingMySQLRepository) Get(ctx context.Context, category, scopeType, scopeID, key string) (*model.AppSetting, error) {
	var row model.AppSetting
	err := r.db.WithContext(ctx).
		Where("category = ? AND scope_type = ? AND scope_id = ? AND `key` = ?", category, scopeType, scopeID, key).
		First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *AppSettingMySQLRepository) Upsert(ctx context.Context, row *model.AppSetting) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "category"},
			{Name: "scope_type"},
			{Name: "scope_id"},
			{Name: "key"},
		},
		DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at"}),
	}).Create(row).Error
}

func (r *AppSettingMySQLRepository) Delete(ctx context.Context, category, scopeType, scopeID, key string) (int64, error) {
	tx := r.db.WithContext(ctx).
		Where("category = ? AND scope_type = ? AND scope_id = ? AND `key` = ?", category, scopeType, scopeID, key).
		Delete(&model.AppSetting{})
	return tx.RowsAffected, tx.Error
}

func (r *AppSettingMySQLRepository) ListByCategoryAndScope(ctx context.Context, category, scopeType, scopeID string) ([]*model.AppSetting, error) {
	var rows []model.AppSetting
	err := r.db.WithContext(ctx).
		Where("category = ? AND scope_type = ? AND scope_id = ?", category, scopeType, scopeID).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]*model.AppSetting, 0, len(rows))
	for i := range rows {
		out = append(out, &rows[i])
	}
	return out, nil
}

func (r *AppSettingMySQLRepository) ListByCategory(ctx context.Context, category string) ([]*model.AppSetting, error) {
	var rows []model.AppSetting
	err := r.db.WithContext(ctx).Where("category = ?", category).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]*model.AppSetting, 0, len(rows))
	for i := range rows {
		out = append(out, &rows[i])
	}
	return out, nil
}
