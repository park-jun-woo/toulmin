//ff:func feature=file type=util control=sequence
//ff:what localFile.Download — opens the file at root/key
package file

import (
	"context"
	"io"
	"os"
	"path/filepath"
)

func (f *localFile) Download(_ context.Context, key string) (io.ReadCloser, error) {
	path := filepath.Join(f.root, key)
	return os.Open(path)
}
