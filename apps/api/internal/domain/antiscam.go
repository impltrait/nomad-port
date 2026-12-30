package domain

import "strings"

// HighRiskKeywords PRD 3.3 & 4 内容层防骗敏感词库（拦截招转培、收费押金、刷单、伪远程）
var HighRiskKeywords = []string{
	"零基础包就业",
	"免费培训",
	"岗前培训收费",
	"培训贷",
	"先交押金",
	"押金",
	"保证金",
	"报名费",
	"刷单",
	"兼职日结",
	"付费内推",
	"试岗不发薪",
	"先坐班半年再远程",
	"先驻场再远程",
	"转正后才远程",
}

// DetectScamKeywords 返回命中的所有防骗敏感词
func DetectScamKeywords(texts ...string) []string {
	joined := strings.ToLower(strings.Join(texts, "\n"))
	hits := []string{}
	for _, kw := range HighRiskKeywords {
		if strings.Contains(joined, strings.ToLower(kw)) {
			hits = append(hits, kw)
		}
	}
	return hits
}
