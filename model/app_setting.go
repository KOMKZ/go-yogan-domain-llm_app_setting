package model

import "time"

// Category values for AppSetting rows.
const (
	CategoryFeatureFlag        = "feature_flag"
	CategoryQuota              = "quota"
	CategoryContentRule        = "content_rule"
	CategoryCustomInstruction  = "custom_instruction"
	CategoryCredentialConfig   = "credential_config"
)

// Scope types.
const (
	ScopeTypeGlobal = "global"
	ScopeTypeAdmin  = "admin"
)

// Keys used with CategoryCredentialConfig (global scope).
const KeyCredentialDomainBlacklist = "credential_domain_blacklist"

// Keys used with CategoryCustomInstruction (admin scope).
const KeyCustomInstructionText = "instructions"

// Keys used with CategoryQuota (admin scope).
const KeyQuotaPayload = "quota"

// Predefined feature flag keys (CHATENT-005).
const (
	FlagChatEnabled       = "chat_enabled"
	FlagFileUploadEnabled = "file_upload_enabled"
	FlagWebSearchEnabled  = "web_search_enabled"
	FlagVisionEnabled     = "vision_enabled"
)

// Quota (CHATENT-004) — JSON payload for CategoryQuota.
type Quota struct {
	AdminID       uint   `json:"admin_id"`
	DailyMessages int    `json:"daily_messages"` // -1 = unlimited
	MonthlyTokens int64  `json:"monthly_tokens"` // -1 = unlimited
	CustomLimit   string `json:"custom_limit"`
}

// ContentRule — JSON payload for CategoryContentRule.
type ContentRule struct {
	ID     string `json:"id"`
	Type   string `json:"type"`
	Value  string `json:"value"`
	Action string `json:"action"`
}

// AppSetting is a single key-value row with category and optional scope.
type AppSetting struct {
	ID        uint   `gorm:"primaryKey;autoIncrement"`
	Category  string `gorm:"size:64;uniqueIndex:idx_cat_scope_key;not null"`
	ScopeType string `gorm:"size:32;uniqueIndex:idx_cat_scope_key;not null;default:global"`
	ScopeID   string `gorm:"size:128;uniqueIndex:idx_cat_scope_key;not null;default:''"`
	Key       string `gorm:"size:256;uniqueIndex:idx_cat_scope_key;not null"`
	Value     string `gorm:"type:text"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// TableName returns the GORM table name.
func (AppSetting) TableName() string { return "app_settings" }
