package errors

import (
	"net/http"

	"github.com/KOMKZ/go-yogan-framework/errcode"
)

// ModuleAppSetting matches common.ModuleAppSetting in rong-llm-api (sub-codes 4400–4499).
const ModuleAppSetting = 68

var (
	ErrContentRuleNotFound = errcode.Register(errcode.New(
		ModuleAppSetting, 4401, "app_setting",
		"error.app_setting.content_rule_not_found", "内容规则不存在",
		http.StatusNotFound,
	))
)
