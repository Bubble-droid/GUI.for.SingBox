package bridge

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestRequestsFailOnNonSuccessStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/ok" {
			_, _ = w.Write([]byte(`{"ok":true}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message":"missing"}`))
	}))
	defer server.Close()

	app := &App{}
	ok := app.Requests(http.MethodGet, server.URL+"/ok", nil, "", RequestOptions{Timeout: 5})
	if !ok.Flag || ok.Status != http.StatusOK || ok.Body != `{"ok":true}` {
		t.Fatalf("unexpected success result: %+v", ok)
	}

	fail := app.Requests(http.MethodGet, server.URL+"/missing", nil, "", RequestOptions{Timeout: 5})
	if fail.Flag {
		t.Fatalf("expected non-success status to fail: %+v", fail)
	}
	if fail.Status != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", fail.Status, http.StatusNotFound)
	}
	if fail.Body != `{"message":"missing"}` {
		t.Fatalf("body = %q", fail.Body)
	}
	if fail.Headers.Get("Content-Type") != "application/json" {
		t.Fatalf("content type = %q", fail.Headers.Get("Content-Type"))
	}
}

func TestDownloadFailOnNonSuccessStatusDoesNotCreateFile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("missing"))
	}))
	defer server.Close()

	target := filepath.Join(t.TempDir(), "download.bin")
	result := (&App{}).Download(http.MethodGet, server.URL, target, nil, "", RequestOptions{Timeout: 5})
	if result.Flag {
		t.Fatalf("expected non-success status to fail: %+v", result)
	}
	if result.Status != http.StatusNotFound || result.Body != "missing" {
		t.Fatalf("unexpected result: %+v", result)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatalf("download target should not be created, stat err = %v", err)
	}
}
