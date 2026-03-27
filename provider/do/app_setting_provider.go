package do

import (
	"github.com/KOMKZ/go-yogan-domain-llm_app_setting/repository"
	"github.com/KOMKZ/go-yogan-domain-llm_app_setting/service"
	"github.com/KOMKZ/go-yogan-framework/logger"
	"github.com/samber/do/v2"
	"gorm.io/gorm"
)

// ProvideAppSettingRepository wires the MySQL implementation.
func ProvideAppSettingRepository(i do.Injector) (repository.AppSettingRepository, error) {
	db, err := do.Invoke[*gorm.DB](i)
	if err != nil {
		return nil, err
	}
	return repository.NewAppSettingMySQLRepository(db), nil
}

// ProvideAppSettingService wires the domain service (expects named logger "app-setting").
func ProvideAppSettingService(i do.Injector) (*service.AppSettingService, error) {
	repo, err := do.Invoke[repository.AppSettingRepository](i)
	if err != nil {
		return nil, err
	}
	log := do.MustInvokeNamed[*logger.CtxZapLogger](i, "app-setting")
	return service.NewAppSettingService(repo, log), nil
}
