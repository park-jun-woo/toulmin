//ff:func feature=file type=util control=sequence
//ff:what TestDownload — outputs the stored body; input, storage, read and output errors pass through
package file

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestDownload(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	Init(NewLocalFile(root))
	ctx := toulmin.NewContext()
	key := toulmin.InSpec{Name: "key", Value: "a.txt"}
	if err := Download(ctx, toulmin.Specs{key, toulmin.OutSpec{Name: "body", Path: []string{"content"}}}); err != nil {
		t.Fatal(err)
	}
	if v, _ := ctx.Get("content"); v != "hello" {
		t.Fatalf("content = %v", v)
	}
	if err := Download(ctx, toulmin.Specs{}); err == nil {
		t.Fatal("missing key: want error")
	}
	if err := Download(ctx, toulmin.Specs{toulmin.InSpec{Name: "key", Value: "missing.txt"}}); err == nil {
		t.Fatal("missing file: want error")
	}
	if err := Download(ctx, toulmin.Specs{key, toulmin.OutSpec{Name: "body"}}); err == nil {
		t.Fatal("bad out path: want error")
	}
	short := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "100")
		_, _ = w.Write([]byte("abc"))
	}))
	defer short.Close()
	Init(NewS3File(newTestS3Client(short.URL), "bkt"))
	if err := Download(ctx, toulmin.Specs{key}); err == nil {
		t.Fatal("truncated body: want error")
	}
}
