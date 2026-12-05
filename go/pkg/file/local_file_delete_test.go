//ff:func feature=file type=util control=sequence
//ff:what TestLocalFileDelete — removes an existing file; a missing file is an error
package file

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalFileDelete(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	path := filepath.Join(root, "a.txt")
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	f := NewLocalFile(root)
	if err := f.Delete(ctx, "a.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("file still there: %v", err)
	}
	if err := f.Delete(ctx, "a.txt"); err == nil {
		t.Fatal("missing file: want error")
	}
}
