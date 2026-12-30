package domain

import (
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"regexp"
	"strings"
	"unicode"
)

var (
	emailRe = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	usccRe  = regexp.MustCompile(`^[0-9A-HJ-NPQRTUWXY]{2}\d{6}[0-9A-HJ-NPQRTUWXY]{10}$`)
)

func IsValidEmail(s string) bool {
	return emailRe.MatchString(strings.TrimSpace(s))
}

func IsValidUSCC(s string) bool {
	return usccRe.MatchString(strings.ToUpper(strings.TrimSpace(s)))
}

func IsValidHTTPURL(s string) bool {
	u, err := url.Parse(strings.TrimSpace(s))
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// NormalizeTags 小写化、去重、限制长度，保证 GIN 索引高效一致
func NormalizeTags(raw []string, maxCount int) []string {
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, t := range raw {
		clean := strings.ToLower(strings.TrimSpace(t))
		clean = strings.ReplaceAll(clean, " ", "-")
		if clean == "" || len(clean) > 32 {
			continue
		}
		if _, ok := seen[clean]; ok {
			continue
		}
		seen[clean] = struct{}{}
		out = append(out, clean)
		if maxCount > 0 && len(out) >= maxCount {
			break
		}
	}
	return out
}

// MakeSlug 生成 SEO 友好且带随机短后缀的唯一 slug
func MakeSlug(prefix, title string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(title)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastDash = false
		} else if unicode.IsSpace(r) || r == '-' || r == '_' || r == '/' {
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
		if b.Len() >= 48 {
			break
		}
	}
	base := strings.Trim(b.String(), "-")
	if base == "" {
		base = prefix
	}
	suffixBytes := make([]byte, 3)
	_, _ = rand.Read(suffixBytes)
	return base + "-" + hex.EncodeToString(suffixBytes)
}

// ComputeTrustScore 根据企业工商核验状态、外包标识与众包反馈计算 0-100 信任分
func ComputeTrustScore(verifyStatus string, isOutsourcingAgency bool, realCount, riskCount int64) int16 {
	base := int64(60)
	switch verifyStatus {
	case "approved", "verified":
		base = 82
	case "pending":
		base = 60
	case "rejected":
		base = 35
	case "suspended", "blacklisted":
		base = 5
	}
	if isOutsourcingAgency {
		base -= 18
	}
	score := base + realCount*2 - riskCount*12
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	return int16(score)
}
