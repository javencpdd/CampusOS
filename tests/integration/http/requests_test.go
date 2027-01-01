package http_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"slices"
	"testing"
)

func response[T any](t *testing.T, b browser, method, path string, input any, status int) T {
	t.Helper()
	data, _ := b.request(t, method, path, input, status)
	var out T
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// Race multiple distinct requests without using testing.T.Fatal in a worker.
func simultaneous(t *testing.T, b browser, method, path string, inputs ...any) []int {
	t.Helper()
	ready := make(chan struct{})
	statuses := make(chan int, len(inputs))
	for _, input := range inputs {
		data, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		req, err := http.NewRequestWithContext(t.Context(), method, b.root+path, bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		go func() {
			<-ready
			res, err := b.client.Do(req)
			if err != nil {
				statuses <- 0
				return
			}
			res.Body.Close()
			statuses <- res.StatusCode
		}()
	}
	close(ready)
	got := make([]int, len(inputs))
	for i := range got {
		got[i] = <-statuses
	}
	slices.Sort(got)
	return got
}

func sendCommand(t *testing.T, b browser, method, path string, d any, start <-chan struct{}) <-chan int {
	t.Helper()
	data, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequestWithContext(t.Context(), method, b.root+path, bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	status := make(chan int, 1)
	go func() {
		if start != nil {
			<-start
		}
		res, err := b.client.Do(req)
		if err != nil {
			status <- 0
			return
		}
		res.Body.Close()
		status <- res.StatusCode
	}()
	return status
}

func sendGet(t *testing.T, b browser, path string) <-chan int {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), "GET", b.root+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	status := make(chan int, 1)
	go func() {
		res, err := b.client.Do(req)
		if err != nil {
			status <- 0
			return
		}
		res.Body.Close()
		status <- res.StatusCode
	}()
	return status
}
