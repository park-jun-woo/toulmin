//ff:func feature=file type=util control=sequence
//ff:what localFile.Upload — creates parent directories, then writes body to root/key
package file

import (
	"context"
	"io"
	"os"
	"path/filepath"
)

func (f *localFile) Upload(_ context.Context, key string, body io.Reader) error {
	path := filepath.Join(f.root, key)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, body)
	return err
}
