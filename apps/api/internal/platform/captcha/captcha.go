package captcha

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// 去除易混淆字符（0/O/1/I/L）
const alphabet = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"

type Challenge struct {
	CaptchaID string `json:"captcha_id"`
	ImageData string `json:"image_data"` // data:image/svg+xml;base64,...
	ExpiresIn int    `json:"expires_in"`
}

type memEntry struct {
	code      string
	expiresAt time.Time
}

// Manager 图形验证码管理器（优先 Redis，Redis 不可用时降级并发安全内存 Map，单次校验即焚防重放）
type Manager struct {
	rdb *goredis.Client
	ttl time.Duration
	mu  sync.Mutex
	mem map[string]memEntry
}

func NewManager(rdb *goredis.Client, ttl time.Duration) *Manager {
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	return &Manager{
		rdb: rdb,
		ttl: ttl,
		mem: make(map[string]memEntry),
	}
}

func (m *Manager) Generate(ctx context.Context) (Challenge, error) {
	idBytes := make([]byte, 12)
	if _, err := rand.Read(idBytes); err != nil {
		return Challenge{}, err
	}
	id := hex.EncodeToString(idBytes)

	code := randomCode(4)
	if m.rdb != nil {
		if err := m.rdb.Set(ctx, "captcha:"+id, code, m.ttl).Err(); err != nil {
			m.storeMem(id, code)
		}
	} else {
		m.storeMem(id, code)
	}

	svg := renderSVG(code)
	dataURL := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svg))
	return Challenge{
		CaptchaID: id,
		ImageData: dataURL,
		ExpiresIn: int(m.ttl.Seconds()),
	}, nil
}

// Verify 大小写不敏感校验，且无论对错立即消费防暴力重放
func (m *Manager) Verify(ctx context.Context, captchaID, inputCode string) bool {
	id := strings.TrimSpace(captchaID)
	code := strings.ToUpper(strings.TrimSpace(inputCode))
	if id == "" || len(code) != 4 {
		return false
	}

	if m.rdb != nil {
		key := "captcha:" + id
		stored, err := m.rdb.GetDel(ctx, key).Result()
		if err == nil {
			return strings.EqualFold(stored, code)
		}
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	entry, ok := m.mem[id]
	delete(m.mem, id)
	if !ok || time.Now().After(entry.expiresAt) {
		return false
	}
	return strings.EqualFold(entry.code, code)
}

func (m *Manager) storeMem(id, code string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	// 轻量清理过期项
	if len(m.mem) > 512 {
		for k, v := range m.mem {
			if now.After(v.expiresAt) {
				delete(m.mem, k)
			}
		}
	}
	m.mem[id] = memEntry{code: code, expiresAt: now.Add(m.ttl)}
}

func randomCode(n int) string {
	var b strings.Builder
	max := big.NewInt(int64(len(alphabet)))
	for i := 0; i < n; i++ {
		idx, _ := rand.Int(rand.Reader, max)
		b.WriteByte(alphabet[idx.Int64()])
	}
	return b.String()
}

func randInt(min, max int) int {
	n, _ := rand.Int(rand.Reader, big.NewInt(int64(max-min+1)))
	return min + int(n.Int64())
}

func renderSVG(code string) string {
	colors := []string{"#047857", "#0f766e", "#1d4ed8", "#334155", "#b45309"}
	var sb strings.Builder
	sb.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="128" height="40" viewBox="0 0 128 40">`)
	sb.WriteString(`<rect width="128" height="40" rx="8" fill="#f8fafc"/>`)

	// 干扰曲线
	for i := 0; i < 4; i++ {
		x1, y1 := randInt(4, 30), randInt(6, 34)
		cx, cy := randInt(40, 88), randInt(4, 36)
		x2, y2 := randInt(96, 124), randInt(6, 34)
		c := colors[randInt(0, len(colors)-1)]
		sb.WriteString(fmt.Sprintf(`<path d="M%d %d Q%d %d %d %d" stroke="%s" stroke-opacity="0.28" stroke-width="1.3" fill="none"/>`, x1, y1, cx, cy, x2, y2, c))
	}

	// 噪点
	for i := 0; i < 18; i++ {
		sb.WriteString(fmt.Sprintf(`<circle cx="%d" cy="%d" r="1" fill="#64748b" fill-opacity="0.35"/>`, randInt(4, 124), randInt(4, 36)))
	}

	// 4 位字符带轻微旋转与偏移
	for i, ch := range code {
		x := 18 + i*26 + randInt(-3, 3)
		y := 27 + randInt(-3, 3)
		rot := randInt(-16, 16)
		c := colors[randInt(0, len(colors)-1)]
		sb.WriteString(fmt.Sprintf(
			`<text x="%d" y="%d" fill="%s" font-family="ui-monospace,SFMono-Regular,Menlo,monospace" font-size="22" font-weight="700" transform="rotate(%d %d %d)">%c</text>`,
			x, y, c, rot, x, y, ch,
		))
	}

	sb.WriteString(`</svg>`)
	return sb.String()
}
