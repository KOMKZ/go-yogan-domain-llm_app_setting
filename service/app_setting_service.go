package service

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	domainerrors "github.com/KOMKZ/go-yogan-domain-llm_app_setting/errors"
	"github.com/KOMKZ/go-yogan-domain-llm_app_setting/model"
	"github.com/KOMKZ/go-yogan-domain-llm_app_setting/repository"
	"github.com/KOMKZ/go-yogan-framework/logger"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// Re-export feature flag keys for callers.
const (
	FlagChatEnabled       = model.FlagChatEnabled
	FlagFileUploadEnabled = model.FlagFileUploadEnabled
	FlagWebSearchEnabled  = model.FlagWebSearchEnabled
	FlagVisionEnabled     = model.FlagVisionEnabled
)

// Quota and ContentRule are persisted as JSON; alias model types for API compatibility.
type Quota = model.Quota
type ContentRule = model.ContentRule

// AppSettingService exposes typed accessors over the key-value app_settings table.
type AppSettingService struct {
	repo repository.AppSettingRepository
	log  *logger.CtxZapLogger
}

// NewAppSettingService constructs the service.
func NewAppSettingService(repo repository.AppSettingRepository, log *logger.CtxZapLogger) *AppSettingService {
	return &AppSettingService{repo: repo, log: log}
}

func adminScopeID(id uint) string {
	return strconv.FormatUint(uint64(id), 10)
}

func defaultFeatureFlagMap() map[string]bool {
	return map[string]bool{
		model.FlagChatEnabled:       true,
		model.FlagFileUploadEnabled: true,
		model.FlagWebSearchEnabled:  true,
		model.FlagVisionEnabled:     true,
	}
}

// GetFeatureFlag returns the flag value; missing rows default to true (legacy in-memory behavior).
func (s *AppSettingService) GetFeatureFlag(ctx context.Context, key string) (bool, error) {
	row, err := s.repo.Get(ctx, model.CategoryFeatureFlag, model.ScopeTypeGlobal, "", key)
	if err != nil {
		return false, err
	}
	if row == nil {
		return true, nil
	}
	v, err := strconv.ParseBool(strings.TrimSpace(row.Value))
	if err != nil {
		s.log.WarnCtx(ctx, "invalid feature flag value, defaulting to true", zap.String("key", key), zap.String("value", row.Value))
		return true, nil
	}
	return v, nil
}

// SetFeatureFlag persists a boolean feature flag (global scope).
func (s *AppSettingService) SetFeatureFlag(ctx context.Context, key string, enabled bool) error {
	val := "false"
	if enabled {
		val = "true"
	}
	row := &model.AppSetting{
		Category:  model.CategoryFeatureFlag,
		ScopeType: model.ScopeTypeGlobal,
		ScopeID:   "",
		Key:       key,
		Value:     val,
	}
	s.log.WarnCtx(ctx, "persist feature flag", zap.String("key", key), zap.Bool("enabled", enabled))
	return s.repo.Upsert(ctx, row)
}

// GetAllFeatureFlags returns all known defaults merged with persisted values.
func (s *AppSettingService) GetAllFeatureFlags(ctx context.Context) (map[string]bool, error) {
	rows, err := s.repo.ListByCategoryAndScope(ctx, model.CategoryFeatureFlag, model.ScopeTypeGlobal, "")
	if err != nil {
		return nil, err
	}
	out := defaultFeatureFlagMap()
	for _, r := range rows {
		v, err := strconv.ParseBool(strings.TrimSpace(r.Value))
		if err != nil {
			s.log.WarnCtx(ctx, "invalid feature flag value, defaulting to true", zap.String("key", r.Key), zap.String("value", r.Value))
			v = true
		}
		out[r.Key] = v
	}
	return out, nil
}

// GetQuota loads quota for an admin; nil if unset.
func (s *AppSettingService) GetQuota(ctx context.Context, adminID uint) (*Quota, error) {
	if adminID == 0 {
		return nil, nil
	}
	row, err := s.repo.Get(ctx, model.CategoryQuota, model.ScopeTypeAdmin, adminScopeID(adminID), model.KeyQuotaPayload)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, nil
	}
	var q Quota
	if err := json.Unmarshal([]byte(row.Value), &q); err != nil {
		return nil, err
	}
	q.AdminID = adminID
	return &q, nil
}

// SetQuota persists quota JSON for an admin.
func (s *AppSettingService) SetQuota(ctx context.Context, adminID uint, quota *Quota) error {
	if adminID == 0 || quota == nil {
		return nil
	}
	quota.AdminID = adminID
	b, err := json.Marshal(quota)
	if err != nil {
		return err
	}
	row := &model.AppSetting{
		Category:  model.CategoryQuota,
		ScopeType: model.ScopeTypeAdmin,
		ScopeID:   adminScopeID(adminID),
		Key:       model.KeyQuotaPayload,
		Value:     string(b),
	}
	return s.repo.Upsert(ctx, row)
}

// ListQuotas returns all persisted admin quotas.
func (s *AppSettingService) ListQuotas(ctx context.Context) ([]*Quota, error) {
	rows, err := s.repo.ListByCategory(ctx, model.CategoryQuota)
	if err != nil {
		return nil, err
	}
	out := make([]*Quota, 0, len(rows))
	for _, r := range rows {
		var q Quota
		if err := json.Unmarshal([]byte(r.Value), &q); err != nil {
			s.log.WarnCtx(ctx, "skip invalid quota row", zap.String("scope_id", r.ScopeID), zap.Error(err))
			continue
		}
		out = append(out, &q)
	}
	return out, nil
}

// ListContentRules returns all content rules (global).
func (s *AppSettingService) ListContentRules(ctx context.Context) ([]*ContentRule, error) {
	rows, err := s.repo.ListByCategoryAndScope(ctx, model.CategoryContentRule, model.ScopeTypeGlobal, "")
	if err != nil {
		return nil, err
	}
	out := make([]*ContentRule, 0, len(rows))
	for _, r := range rows {
		var rule ContentRule
		if err := json.Unmarshal([]byte(r.Value), &rule); err != nil {
			s.log.WarnCtx(ctx, "skip invalid content rule row", zap.String("key", r.Key), zap.Error(err))
			continue
		}
		rule.ID = r.Key
		out = append(out, &rule)
	}
	return out, nil
}

// AddContentRule inserts a rule and returns its generated id.
func (s *AppSettingService) AddContentRule(ctx context.Context, rule *ContentRule) (string, error) {
	if rule == nil {
		return "", errors.New("content rule is nil")
	}
	id := "cr-" + strings.ReplaceAll(uuid.New().String(), "-", "")
	rule.ID = id
	b, err := json.Marshal(rule)
	if err != nil {
		return "", err
	}
	row := &model.AppSetting{
		Category:  model.CategoryContentRule,
		ScopeType: model.ScopeTypeGlobal,
		ScopeID:   "",
		Key:       id,
		Value:     string(b),
	}
	if err := s.repo.Upsert(ctx, row); err != nil {
		return "", err
	}
	return id, nil
}

// DeleteContentRule removes a rule by id.
func (s *AppSettingService) DeleteContentRule(ctx context.Context, id string) error {
	n, err := s.repo.Delete(ctx, model.CategoryContentRule, model.ScopeTypeGlobal, "", id)
	if err != nil {
		return err
	}
	if n == 0 {
		return domainerrors.ErrContentRuleNotFound
	}
	return nil
}

// GetCustomInstructions returns text for an admin.
func (s *AppSettingService) GetCustomInstructions(ctx context.Context, adminID uint) (string, error) {
	if adminID == 0 {
		return "", nil
	}
	row, err := s.repo.Get(ctx, model.CategoryCustomInstruction, model.ScopeTypeAdmin, adminScopeID(adminID), model.KeyCustomInstructionText)
	if err != nil {
		return "", err
	}
	if row == nil {
		return "", nil
	}
	return row.Value, nil
}

// SetCustomInstructions stores custom instructions for an admin.
func (s *AppSettingService) SetCustomInstructions(ctx context.Context, adminID uint, text string) error {
	if adminID == 0 {
		return nil
	}
	row := &model.AppSetting{
		Category:  model.CategoryCustomInstruction,
		ScopeType: model.ScopeTypeAdmin,
		ScopeID:   adminScopeID(adminID),
		Key:       model.KeyCustomInstructionText,
		Value:     text,
	}
	return s.repo.Upsert(ctx, row)
}

// GetCredentialDomainBlacklist returns the global domain denylist.
func (s *AppSettingService) GetCredentialDomainBlacklist(ctx context.Context) ([]string, error) {
	row, err := s.repo.Get(ctx, model.CategoryCredentialConfig, model.ScopeTypeGlobal, "", model.KeyCredentialDomainBlacklist)
	if err != nil {
		return nil, err
	}
	if row == nil || strings.TrimSpace(row.Value) == "" {
		return nil, nil
	}
	var list []string
	if err := json.Unmarshal([]byte(row.Value), &list); err != nil {
		return nil, err
	}
	return list, nil
}

// SetCredentialDomainBlacklist replaces the global denylist.
func (s *AppSettingService) SetCredentialDomainBlacklist(ctx context.Context, domains []string) error {
	b, err := json.Marshal(domains)
	if err != nil {
		return err
	}
	row := &model.AppSetting{
		Category:  model.CategoryCredentialConfig,
		ScopeType: model.ScopeTypeGlobal,
		ScopeID:   "",
		Key:       model.KeyCredentialDomainBlacklist,
		Value:     string(b),
	}
	return s.repo.Upsert(ctx, row)
}

// IsDomainBlacklisted checks the denylist (case-insensitive, trimmed).
func (s *AppSettingService) IsDomainBlacklisted(ctx context.Context, domain string) (bool, error) {
	list, err := s.GetCredentialDomainBlacklist(ctx)
	if err != nil {
		return false, err
	}
	if len(list) == 0 {
		return false, nil
	}
	domain = strings.TrimSpace(strings.ToLower(domain))
	for _, b := range list {
		if strings.ToLower(strings.TrimSpace(b)) == domain {
			return true, nil
		}
	}
	return false, nil
}
