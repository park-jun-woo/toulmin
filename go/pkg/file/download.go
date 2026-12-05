//ff:func feature=file type=util control=sequence
//ff:what Download — do: reads key from the default FileModel and outputs its body
package file

import (
	"io"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// Download is the file-download do (@func download, @error 404): it reads
// key from the FileModel set by Init and writes the content as a string to
// the "body" output. A missing file (404) or I/O failure is returned as the
// backend's error.
func Download(ctx toulmin.Context, specs toulmin.Specs) error {
	key, err := toulmin.Arg[string](ctx, specs, "key")
	if err != nil {
		return err
	}
	rc, err := defaultModel.Download(toulmin.GoContext(ctx), key)
	if err != nil {
		return err
	}
	defer rc.Close()
	data, err := io.ReadAll(rc)
	if err != nil {
		return err
	}
	return specs.Set(ctx, "body", string(data))
}
