package irnoti

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRetryRules(t *testing.T) {
	cases := []struct {
		name, retryAfter, key string
		status, want          int
	}{
		{"short 429 without a key", "0", "", 429, 2},
		{"long 429", "3600", "k1", 429, 1},
		{"5xx with an honoured key", "", "k1", 503, 2},
		{"5xx without a key", "", "", 503, 1},
	}
	for _, tc := range cases {
		calls := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			calls++
			if tc.retryAfter != "" {
				w.Header().Set("Retry-After", tc.retryAfter)
			}
			w.WriteHeader(tc.status)
		}))
		c := New("k", WithBaseURL(srv.URL))
		_, err := c.SMS.Send(context.Background(), SendParams{To: []string{"0912"}, Text: "x", IdempotencyKey: tc.key})
		srv.Close()
		if err == nil || calls != tc.want {
			t.Errorf("%s: err=%v calls=%d want %d", tc.name, err, calls, tc.want)
		}
	}
}
