package service

import (
	"strings"

	"github.com/tidwall/gjson"
)

// 本地能力（Prompt Risk、请求拦截）对 Gemini Interactions API `input` 的用户文本抽取。
// 上游内容审核用 moderationTextCollector.collectGeminiInteractionInput，只看末项且不识别
// user_input step；这里沿用 Prompt Risk 的“最新一轮连续用户输入”语义，两者互不影响。

// geminiInteractionItems 把 input 的字符串、单对象、数组三种形态统一成 item 列表。
func geminiInteractionItems(input gjson.Result) []gjson.Result {
	switch {
	case input.Type == gjson.String, input.IsObject():
		return []gjson.Result{input}
	case input.IsArray():
		return input.Array()
	default:
		return nil
	}
}

// isGeminiInteractionUserItem 判断 item 是否为用户输入：带 role 时只认 user；不带 role 时排除
// 模型输出、思考、系统输入与工具调用/结果 step，其余（user_input step、裸 content）都按用户输入处理。
func isGeminiInteractionUserItem(item gjson.Result) bool {
	if item.Type == gjson.String {
		return true
	}
	if !item.IsObject() {
		return false
	}
	typ := strings.ToLower(strings.TrimSpace(item.Get("type").String()))
	switch typ {
	case "model_output", "thought", "system_input":
		return false
	}
	if strings.HasSuffix(typ, "_call") || strings.HasSuffix(typ, "_result") {
		return false
	}
	role := strings.ToLower(strings.TrimSpace(item.Get("role").String()))
	return role == "" || role == "user"
}

func (collector moderationTextCollector) collectGeminiInteractionUserItem(item gjson.Result, parts *[]string, images *[]string) {
	if item.Type == gjson.String {
		collector.addModerationText(parts, item.String())
		return
	}
	if text := item.Get("text"); text.Type == gjson.String {
		collector.addModerationText(parts, text.String())
	}
	collector.collectContentValue(item.Get("content"), parts, images)
	if arr := item.Get("parts"); arr.IsArray() {
		collector.collectGeminiInteractionParts(arr, parts, images)
	}
	switch strings.ToLower(strings.TrimSpace(item.Get("type").String())) {
	case "image", "image_url", "input_image":
		collector.collectContentValue(item, parts, images)
	}
	if images != nil {
		addGeminiModerationImage(images, item)
	}
}

// collectGeminiInteractionUserInput 按 Prompt Risk 的 scope 收集：full 为全部用户输入，否则只取最新一轮。
func collectGeminiInteractionUserInput(input gjson.Result, full bool, parts *[]string, images *[]string) {
	(moderationTextCollector{filterReminders: true}).collectGeminiInteractionInputByScope(input, full, parts, images)
}

func (collector moderationTextCollector) collectGeminiInteractionInputByScope(input gjson.Result, full bool, parts *[]string, images *[]string) {
	items := geminiInteractionItems(input)
	start, end := 0, len(items)
	if !full {
		start, end = newestUserRange(items, isGeminiInteractionUserItem)
	}
	for _, item := range items[start:end] {
		if isGeminiInteractionUserItem(item) {
			collector.collectGeminiInteractionUserItem(item, parts, images)
		}
	}
}

// NewestGeminiInteractionUserText 返回 Interactions `input` 最新一轮用户文本，供请求拦截匹配。
func NewestGeminiInteractionUserText(input gjson.Result) string {
	var parts []string
	(moderationTextCollector{}).collectGeminiInteractionInputByScope(input, false, &parts, nil)
	return strings.TrimSpace(strings.Join(parts, "\n"))
}
