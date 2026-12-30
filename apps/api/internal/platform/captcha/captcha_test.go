package captcha

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestCaptchaGenerateAndVerifyOnce(t *testing.T) {
	mgr := NewManager(nil, 2*time.Minute)
	ch, err := mgr.Generate(context.Background())
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if ch.CaptchaID == "" || !strings.HasPrefix(ch.ImageData, "data:image/svg+xml;base64,") {
		t.Fatalf("unexpected challenge: %+v", ch)
	}

	// 取出内存中真值测试单次消费逻辑
	mgr.mu.Lock()
	realCode := mgr.mem[ch.CaptchaID].code
	mgr.mu.Unlock()

	if !mgr.Verify(context.Background(), ch.CaptchaID, strings.ToLower(realCode)) {
		t.Fatal("expected lowercase valid captcha to succeed")
	}
	// 第二次重放必须失败
	if mgr.Verify(context.Background(), ch.CaptchaID, realCode) {
		t.Fatal("expected replay of consumed captcha to fail")
	}
}
