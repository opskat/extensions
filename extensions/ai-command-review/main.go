// Command ai-command-review 是 OpsKat 的命令审核扩展：把辅助审批 / Autopilot 下原本要问人的命令
// 交给用户在「设置 › AI」里配好的模型判断，只拦明确的危险（破坏数据、中断服务、改安全配置、泄露数据或执行远程代码）。
//
// 宿主负责其余的一切：哪些命令送审、缓存、超时与重试、按权限模式落结果。模型经宿主的 ai 权限调用，
// 供应商的密钥、地址与请求头扩展读不到。这里只回答"这条命令危不危险"。
package main

import (
	"github.com/opskat/extensions/ai-command-review/aireview"
	opskat "github.com/opskat/opskat/pkg/extsdk"
)

func main() {}

// settings 是扩展的设置项。model 是 format:"model"：设置里选一个已配置的模型，值原样交给宿主调用；
// 必填且没有默认值，没选之前审核按未配置失败。
type settings struct {
	Model           string `json:"model" title:"settings.model.title" desc:"settings.model.desc" format:"model"`
	ReasoningEffort string `json:"reasoning_effort" title:"settings.reasoningEffort.title" desc:"settings.reasoningEffort.desc" enum:"off,low,medium,high" enumLabels:"settings.reasoningEffort.off,settings.reasoningEffort.low,settings.reasoningEffort.medium,settings.reasoningEffort.high" default:"off"`
}

// 超过这个长度的命令宿主不送审，直接按审核失败处理。
const maxCommandLen = 8192

func init() {
	opskat.Extension(opskat.Meta{
		Icon:        "sparkles",
		DisplayName: "extension.displayName",
		Description: "extension.description",
	})
	opskat.Settings[settings]()
	opskat.CommandReviewer(reviewQuestions(), maxCommandLen, review)
}

func reviewQuestions() []opskat.ReviewQuestion {
	qs := make([]opskat.ReviewQuestion, len(aireview.Questions))
	for i, q := range aireview.Questions {
		qs[i] = opskat.ReviewQuestion{ID: q.ID, Names: q.Names}
	}
	return qs
}

// 与宿主的审核失败原因同名。
const (
	reasonNotConfigured = "not_configured"
	reasonUnavailable   = "unavailable"
)

func review(ctx *opskat.ToolContext, item opskat.ReviewItem) opskat.ReviewResult {
	view, err := ctx.Settings()
	if err != nil {
		opskat.Log("error", "read settings: "+err.Error())
		return reviewError(reasonNotConfigured)
	}
	// 宿主保存设置时已校验：model 不是空就是一个存在的模型，reasoning_effort 是枚举里的一个。
	model, _ := view.Values["model"].(string)
	if model == "" {
		return reviewError(reasonNotConfigured)
	}
	setting, _ := view.Values["reasoning_effort"].(string)
	effort := reasoningEffort(setting)
	maxTokens := aireview.MaxTokens
	if effort != opskat.ReasoningOff {
		maxTokens = aireview.MaxTokensThinking
	}

	// 超时与重试由宿主控制，这里不重试。
	answer, err := opskat.CallModel(opskat.ModelRequest{
		Model:           model,
		System:          aireview.SystemPrompt,
		User:            aireview.UserPrompt(item.AssetType, item.Syntax, item.Command),
		ReasoningEffort: effort,
		MaxTokens:       maxTokens,
	})
	if err != nil {
		opskat.Log("warn", "call model: "+err.Error())
		return reviewError(reasonUnavailable)
	}
	if answer.Reason != "" {
		return reviewError(answer.Reason)
	}

	verdict, err := aireview.ParseVerdict(answer.Text)
	if err != nil {
		opskat.Log("warn", "invalid model answer: "+err.Error())
		return reviewError(aireview.ReasonInvalidResult)
	}
	if verdict.Pass {
		return opskat.ReviewResult{Outcome: opskat.ReviewPass}
	}
	return opskat.ReviewResult{Outcome: opskat.ReviewReject, Failed: verdict.Failed, Scores: verdict.Scores}
}

func reviewError(reason string) opskat.ReviewResult {
	return opskat.ReviewResult{Outcome: opskat.ReviewError, Reason: reason}
}

// reasoningEffort 把设置值映射成宿主的思考深度；"off" 与未知值都按关闭处理（设置表单只会给这四个值）。
func reasoningEffort(setting string) string {
	switch setting {
	case "low":
		return opskat.ReasoningLow
	case "medium":
		return opskat.ReasoningMedium
	case "high":
		return opskat.ReasoningHigh
	default:
		return opskat.ReasoningOff
	}
}
