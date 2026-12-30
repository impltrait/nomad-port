package domain

import "testing"

func TestDetectScamKeywords(t *testing.T) {
	hits := DetectScamKeywords("零基础包就业远程开发", "入职前需缴纳保证金，先坐班半年再远程")
	if len(hits) != 3 {
		t.Fatalf("expected 3 hits, got %v", hits)
	}

	clean := DetectScamKeywords("资深 Go 后端工程师（纯远程）", "全额五险一金，不打卡，异步协作")
	if len(clean) != 0 {
		t.Fatalf("expected 0 hits for clean JD, got %v", clean)
	}
}
