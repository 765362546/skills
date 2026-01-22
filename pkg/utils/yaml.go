package utils

import (
	"regexp"
	"strings"
)

// ExtractYamlField 从SKILL.md文件内容中提取指定的YAML字段值
func ExtractYamlField(content, field string) string {
	// 匹配YAML块中的指定字段
	re := regexp.MustCompile(`(?i)^` + field + `:\s*(.*)$`)
	
	// 分割内容为行
	lines := strings.Split(content, "\n")
	
	// 遍历行，查找匹配的字段
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		matches := re.FindStringSubmatch(trimmed)
		if len(matches) > 1 {
			return strings.TrimSpace(matches[1])
		}
	}
	
	return ""
}