package trace

import (
	"sync"
	"testing"
	"time"
)

func TestMeterUsesRecentRequestsOnly(t *testing.T) {
	m := Route("identity.scope")
	if m.Read().Samples != 0 {
		t.Fatal("nonempty meter")
	}
	for i := 1; i <= 100; i++ {
		m.Record(200, time.Duration(i)*time.Microsecond, 5*time.Microsecond, 3)
	}
	s := m.Read()
	if s.Samples != 100 || s.P50US != 50 || s.P95US != 95 || s.SQLP95US != 5 || s.SQLCount != 300 {
		t.Fatal(s)
	}
	for i := 0; i < Window; i++ {
		m.Record(404, time.Millisecond, 0, 0)
	}
	m.Record(503, time.Millisecond, 0, 1)
	s = m.Read()
	if s.Operation != "identity.scope" || s.ClientErrors != Window-1 || s.ServerErrors != 1 || s.P50US != 1000 || s.SQLCount != 1 || s.Samples != Window {
		t.Fatal(s)
	}
}

func TestConcurrentMetrics(t *testing.T) {
	m := Route("example.query")
	var g sync.WaitGroup
	for range 6 {
		g.Go(func() {
			for range 1000 {
				m.Record(204, time.Second, time.Millisecond, 2)
				_ = m.Read()
			}
		})
	}
	g.Wait()
	if s := m.Read(); s.SQLCount != Window*2 || s.Samples != Window {
		t.Fatal(s)
	}
}
