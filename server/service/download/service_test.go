package download

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestImagePublishedOnlyAfterSuccessfulTransfer(t *testing.T) {
	dir := t.TempDir()
	old := sentinelPath
	defer func() { sentinelPath = old }()
	sentinelPath = filepath.Join(dir, "status")
	dest := filepath.Join(dir, "disk.iso")
	if err := os.WriteFile(dest, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/error":
			http.Error(w, "missing", 404)
		case "/partial":
			w.Header().Set("Content-Length", "100")
			w.Write([]byte("short"))
		case "/ok":
			w.Write([]byte("complete"))
		}
	}))
	defer server.Close()
	for _, path := range []string{"/error", "/partial", "/empty", "/ok"} {
		err := saveImage(server.URL+path, dest)
		if (err == nil) != (path == "/ok") {
			t.Fatalf("%s: %v", path, err)
		}
		want := "original"
		if path == "/ok" {
			want = "complete"
		}
		got, err := os.ReadFile(dest)
		if err != nil || string(got) != want {
			t.Fatalf("%s: got %q, %v", path, got, err)
		}
	}
}
