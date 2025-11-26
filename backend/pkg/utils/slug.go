package utils

import (
	"regexp"
	"strings"
)

// GenerateSlug 生成URL友好的slug
func GenerateSlug(s string) string {
	// 转小写
	s = strings.ToLower(s)

	// 替换空格为连字符
	s = strings.ReplaceAll(s, " ", "-")

	// 只保留字母、数字、连字符和中文
	reg := regexp.MustCompile(`[^a-z0-9\-\p{Han}]+`)
	s = reg.ReplaceAllString(s, "")

	// 移除连续的连字符
	reg = regexp.MustCompile(`-+`)
	s = reg.ReplaceAllString(s, "-")

	// 移除首尾连字符
	s = strings.Trim(s, "-")

	return s
}

// TruncateString 截断字符串
func TruncateString(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + "..."
}
