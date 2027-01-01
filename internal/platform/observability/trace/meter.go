package trace

import (
	"slices"
	"sync"
	"time"
)

// Window keeps at most this many completed requests per installed route.
// This is an instance-local diagnostic, independent of the general log.
const Window = 128

type Summary struct {
	Operation    string `json:"operation"`
	Samples      int    `json:"samples"`
	ClientErrors int    `json:"clientErrors"`
	ServerErrors int    `json:"serverErrors"`
	P50US        int64  `json:"p50Us"`
	P95US        int64  `json:"p95Us"`
	SQLP95US     int64  `json:"sqlP95Us"`
	SQLCount     int64  `json:"sqlCount"`
}

type measurement struct {
	status                int
	elapsed, sql, queries int64
}

// Each route has one independent buffer. The operation name is fixed at
// registration, so neither paths nor client input can create metric keys.
type Meter struct {
	op      string
	mu      sync.Mutex
	recent  [Window]measurement
	next, n int
}

func Route(op string) *Meter { return &Meter{op: op} }

func (m *Meter) Record(status int, elapsed, sql time.Duration, queries int64) {
	m.mu.Lock()
	m.recent[m.next] = measurement{status, elapsed.Microseconds(), sql.Microseconds(), queries}
	m.next = (m.next + 1) % Window
	m.n = min(Window, m.n+1)
	m.mu.Unlock()
}

func (m *Meter) Read() Summary {
	m.mu.Lock()
	items := m.recent
	n := m.n
	m.mu.Unlock()
	result := Summary{Operation: m.op, Samples: n}
	if n == 0 {
		return result
	}
	var elapsed, sql [Window]int64
	for i, s := range items[:n] {
		elapsed[i], sql[i] = s.elapsed, s.sql
		result.SQLCount += s.queries
		if s.status >= 500 {
			result.ServerErrors++
		} else if s.status >= 400 {
			result.ClientErrors++
		}
	}
	slices.Sort(elapsed[:n])
	slices.Sort(sql[:n])
	result.P50US = elapsed[(n*50-1)/100]
	result.P95US = elapsed[(n*95-1)/100]
	result.SQLP95US = sql[(n*95-1)/100]
	return result
}
