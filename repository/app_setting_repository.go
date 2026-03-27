package repository

import (
	"context"

	"github.com/KOMKZ/go-yogan-domain-llm_app_setting/model"
)

// AppSettingRepository persists key-value app settings.
type AppSettingRepository interface {
	Get(ctx context.Context, category, scopeType, scopeID, key string) (*model.AppSetting, error)
	Upsert(ctx context.Context, row *model.AppSetting) error
	Delete(ctx context.Context, category, scopeType, scopeID, key string) (int64, error)
	ListByCategoryAndScope(ctx context.Context, category, scopeType, scopeID string) ([]*model.AppSetting, error)
	ListByCategory(ctx context.Context, category string) ([]*model.AppSetting, error)
}
