package cache

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestGetOrLoadSingleflight(t *testing.T) {
	m, err := NewMultiLevel(1024*1024, 10*time.Second, nil)
	if err != nil {
		t.Fatalf("NewMultiLevel failed: %v", err)
	}
	defer m.Close()

	var calls atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			val, loadErr := GetOrLoad(context.Background(), m, "hot:key", 10*time.Second, 0, func(ctx context.Context) (string, error) {
				calls.Add(1)
				time.Sleep(30 * time.Millisecond)
				return "payload", nil
			})
			if loadErr != nil || val != "payload" {
				t.Errorf("unexpected result: val=%q err=%v", val, loadErr)
			}
		}()
	}
	wg.Wait()

	if c := calls.Load(); c != 1 {
		t.Fatalf("expected singleflight loader to run once, got %d", c)
	}
}
