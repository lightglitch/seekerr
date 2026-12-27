package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// MDBList answers with a Retry-After of 0, and refuses again when the call comes back at once.
func TestRetryWaits(t *testing.T) {
	var calls []time.Time
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls = append(calls, time.Now())
		w.Header().Set("Retry-After", "0")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()
	const wait = 50 * time.Millisecond
	client := New(time.Minute, 1, wait, time.Second, "test")
	if _, _, err := client.Do(t.Context(), Request{URL: server.URL}); !IsStatus(err, http.StatusTooManyRequests) {
		t.Errorf("got %v", err)
	}
	if len(calls) != 2 || calls[1].Sub(calls[0]) < wait {
		t.Errorf("called at %v, want 2 calls with %v between them", calls, wait)
	}
}
