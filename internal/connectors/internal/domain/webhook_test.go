package domain

import "testing"

func TestRetryRequiresIdempotencyAndTransientFailure(t *testing.T) {
	for _, status := range []int{0, 200, 204, 301, 400, 408, 429, 503} {
		for _, safe := range []bool{true, false} {
			for generation := 1; generation <= 3; generation++ {
				j := Job{Idempotent: safe, Generation: generation}
				got := Finish(j, status, "")
				want := "unknown"
				if status == 200 || status == 204 {
					want = "sent"
				}
				if safe && generation < 3 && (status == 0 || status == 408 || status == 429 || status == 503) {
					want = "retry"
				}
				if got.State != want || (got.Delay > 0) != (want == "retry") {
					t.Fatal(j, status, got)
				}
				if Finish(j, 0, "interrupted").State != "unknown" {
					t.Fatal("automatic replay after cancellation")
				}
			}
		}
	}
}
