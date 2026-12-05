//ff:func feature=file type=util control=sequence
//ff:what localFile.Delete — removes the file at root/key; an already missing file is success
package file

import (
	"context"
	"os"
	"path/filepath"
)

// Delete removes root/key. A file that does not exist is not an error:
// deleting is idempotent (HTTP 204 either way).
func (f *localFile) Delete(_ context.Context, key string) error {
	err := os.Remove(filepath.Join(f.root, key))
	if isNotFound(err) {
		return nil
	}
	return err
}
