//ff:func feature=file type=util control=sequence
//ff:what localFile.Delete — removes the file at root/key
package file

import (
	"context"
	"os"
	"path/filepath"
)

func (f *localFile) Delete(_ context.Context, key string) error {
	path := filepath.Join(f.root, key)
	return os.Remove(path)
}
