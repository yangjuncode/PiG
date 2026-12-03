// 中文导读：OpenAI completions 的 compat 修正：各第三方兼容实现的差异位。
package ai

import (
	"reflect"
	"strings"

	"github.com/MichaelKinsy/PiG/internal/jsstring"
)

// detectOpenAICompletionsCompat is openai-completions.ts detectCompat: the compat flags a provider name, base URL and model id imply.
func detectOpenAICompletionsCompat(providerID, baseURL, modelID string) OpenAICompat {
	has := func(parts ...string) bool {
		for _, part := range parts {
			if strings.Contains(baseURL, part) {
				return true
			}
		}
		return false
	}
	//portlint:allow providerliteral detectCompat special-cases these providers by name and base URL in Pi (openai-completions.ts:1593-1694)
	isZai := providerID == "zai" || providerID == "zai-coding-cn" || has("api.z.ai", "open.bigmodel.cn")
	//portlint:allow providerliteral detectCompat special-cases these providers by name and base URL in Pi (openai-completions.ts:1593-1694)
	isTogether := providerID == "together" || has("api.together.ai", "api.together.xyz")
	//portlint:allow providerliteral detectCompat special-cases these providers by name and base URL in Pi (openai-completions.ts:1593-1694)
	isMoonshot := providerID == "moonshotai" || providerID == "moonshotai-cn" || has("api.moonshot.")
	//portlint:allow providerliteral detectCompat special-cases these providers by name and base URL in Pi (openai-completions.ts:1593-1694)
	isOpenRouter := providerID == "openrouter" || has("openrouter.ai")
	//portlint:allow providerliteral detectCompat special-cases these providers by name and base URL in Pi (openai-completions.ts:1593-1694)
	isCloudflareWorkersAI := providerID == "cloudflare-workers-ai" || has("api.cloudflare.com")
	//portlint:allow providerliteral detectCompat special-cases these providers by name and base URL in Pi (openai-completions.ts:1593-1694)
	isCloudflareAIGateway := providerID == "cloudflare-ai-gateway" || has("gateway.ai.cloudflare.com")
	//portlint:allow providerliteral detectCompat special-cases these providers by name and base URL in Pi (openai-completions.ts:1593-1694)
	isNvidia := providerID == "nvidia" || has("integrate.api.nvidia.com")
	//portlint:allow providerliteral detectCompat special-cases these providers by name and base URL in Pi (openai-completions.ts:1593-1694)
	isAntLing := providerID == "ant-ling" || has("api.ant-ling.com")
	//portlint:allow providerliteral detectCompat special-cases these providers by name and base URL in Pi (openai-completions.ts:1593-1694)
	isCerebras := providerID == "cerebras" || has("cerebras.ai")
	//portlint:allow providerliteral detectCompat special-cases these providers by name and base URL in Pi (openai-completions.ts:1593-1694)
	isDeepSeek := providerID == "deepseek" || strings.Contains(jsstring.ToLower(baseURL), "deepseek.com")
	//portlint:allow providerliteral detectCompat special-cases these providers by name and base URL in Pi (openai-completions.ts:1593-1694)
	isNonStandard := isNvidia || isCerebras || providerID == "xai" || has("api.x.ai") || isTogether || has("chutes.ai") || isDeepSeek || isZai || isMoonshot ||
		//portlint:allow providerliteral detectCompat special-cases these providers by name and base URL in Pi (openai-completions.ts:1593-1694)
		providerID == "opencode" || has("opencode.ai") || isCloudflareWorkersAI || isCloudflareAIGateway || isAntLing
	useMaxTokens := has("chutes.ai") || isDeepSeek || isMoonshot || isCloudflareAIGateway || isTogether || isNvidia || isAntLing || isZai
	//portlint:allow providerliteral detectCompat special-cases these providers by name and base URL in Pi (openai-completions.ts:1593-1694)
	isGrok := providerID == "xai" || has("api.x.ai")
	// The developer role is OpenAI's. Other hosts' chat templates often reject it (#10741),
	// and every host accepts system, so only OpenAI's own API gets developer by default.
	// Mirrors packages/ai/src/api/openai-completions.ts:1643 (Pi b82477b7b).
	//portlint:allow providerliteral detectCompat special-cases these providers by name and base URL in Pi (openai-completions.ts:1593-1694)
	isOpenAI := providerID == "openai" || has("api.openai.com")

	// 兼容位推导（与上游 detectCompat 同序）：
	//  1. 非标准实现拒收 max_completion_tokens，只认老字段
	//     max_tokens——名单内 provider 换字段名；
	//  2. thinking 块的回放格式各家不同，provider 特判优先
	//     于默认 "openai"；
	//  3. cache_control 只有 OpenRouter 上 anthropic/ 前缀的
	//     模型用 Anthropic 格式；
	//  4. 会话亲和性头：OpenRouter 用自己的格式。
	maxTokensField := "max_completion_tokens"
	if useMaxTokens {
		maxTokensField = "max_tokens"
	}
	thinkingFormat := "openai"
	switch {
	case isDeepSeek || isAntLing:
		thinkingFormat = "deepseek"
	case isZai:
		thinkingFormat = "zai"
	case isTogether:
		thinkingFormat = "together"
	case isOpenRouter:
		thinkingFormat = "openrouter"
	}
	cacheControlFormat := ""
	//portlint:allow providerliteral detectCompat special-cases these providers by name and base URL in Pi (openai-completions.ts:1593-1694)
	if providerID == "openrouter" && strings.HasPrefix(modelID, "anthropic/") {
		cacheControlFormat = "anthropic"
	}
	sessionAffinityFormat := SessionAffinityOpenAI
	if isOpenRouter {
		sessionAffinityFormat = SessionAffinityOpenRouter
	}
	return OpenAICompat{
		SupportsStore:                               new(!isNonStandard),
		SupportsDeveloperRole:                       new(isOpenAI),
		SupportsReasoningEffort:                     new(!isGrok && !isZai && !isMoonshot && !isTogether && !isCloudflareAIGateway && !isNvidia && !isAntLing),
		SupportsUsageInStreaming:                    new(true),
		SupportsFinishReason:                        new(true),
		MaxTokensField:                              maxTokensField,
		RequiresToolResultName:                      new(false),
		RequiresAssistantAfterToolResult:            new(false),
		RequiresNonNullAssistantContent:             new(false),
		RequiresToolsWithToolHistory:                new(false),
		RequiresThinkingAsText:                      new(false),
		RequiresReasoningContentOnAssistantMessages: new(isDeepSeek),
		ThinkingFormat:                              thinkingFormat,
		ZaiToolStream:                               new(false),
		SupportsThinkingTokenBudget:                 new(false),
		// OpenAI compatibility alone does not imply strict JSON-schema tool support.
		SupportsStrictMode:             new(false),
		SupportsOpenAIGrammarTools:     new(false),
		SupportsMidConvoSystemMessages: new(false),
		SupportsMidConvoToolAdditions:  new(false),
		CacheControlFormat:             cacheControlFormat,
		SendSessionAffinityHeaders:     new(isOpenRouter),
		SessionAffinityFormat:          sessionAffinityFormat,
		SupportsLongCacheRetention:     new(!isTogether && !isCloudflareWorkersAI && !isCloudflareAIGateway && !isNvidia && !isAntLing),
	}
}

// getOpenAICompletionsCompat is openai-completions.ts getCompat: the detected compat with each setting the model's own compat gives overlaid.
func getOpenAICompletionsCompat(providerID, baseURL, modelID string, model *OpenAICompat) *OpenAICompat {
	detected := detectOpenAICompletionsCompat(providerID, baseURL, modelID)
	if model == nil {
		return &detected
	}
	merged := reflect.ValueOf(&detected).Elem()
	overlay := reflect.ValueOf(*model)
	for i := range overlay.NumField() {
		if field := merged.Type().Field(i); field.IsExported() && !overlay.Field(i).IsZero() {
			merged.Field(i).Set(overlay.Field(i))
		}
	}
	// The overlay sets exported fields; the member order of the model's compat objects goes with them.
	if detected.ThinkingFormat == "ant-ling" {
		// Deprecated alias: keep existing models.json files valid now that Ant Ling uses the DeepSeek toggle.
		detected.ThinkingFormat = "deepseek"
	}
	detected.objectOrder = model.objectOrder
	return &detected
}
