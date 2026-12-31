package httpx

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetJSONWithHeaders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("User-Agent"); got != "TestBot/1.0" {
			t.Errorf("User-Agent = %q, want TestBot/1.0", got)
		}
		if got := r.Header.Get("X-Test"); got != "yes" {
			t.Errorf("X-Test = %q, want yes", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	var out struct {
		OK bool `json:"ok"`
	}
	err := GetJSONWithHeaders(context.Background(), srv.Client(), srv.URL,
		map[string]string{"User-Agent": "TestBot/1.0", "X-Test": "yes"}, &out)
	if err != nil {
		t.Fatalf("GetJSONWithHeaders: %v", err)
	}
	if !out.OK {
		t.Fatal("response was not decoded")
	}
}
