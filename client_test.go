package avassasdk

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUserAgent(t *testing.T) {
	for _, tc := range []struct{ configured, want string }{
		{"", DefaultUserAgent},
		{"my-tool/1.0", "my-tool/1.0"},
	} {
		var got string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			got = r.Header.Get("User-Agent")
		}))
		c, err := NewClient(Config{BaseURL: srv.URL, Token: "t", UserAgent: tc.configured})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.Do(context.Background(), http.MethodGet, "/", nil, RequestOptions{}); err != nil {
			t.Fatal(err)
		}
		srv.Close()
		if got != tc.want {
			t.Errorf("configured %q: server got User-Agent %q, want %q", tc.configured, got, tc.want)
		}
	}
}
