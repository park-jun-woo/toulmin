//ff:func feature=file type=util control=sequence
//ff:what wrapNotFound — turns a backend "not found" error into a 404 ServiceError; other errors pass through
package file

import (
	"errors"
	"io/fs"

	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	toulminerrors "github.com/park-jun-woo/toulmin/go/pkg/errors"
)

// wrapNotFound wraps err as errors.Wrap(404, "not_found", "file not found",
// err) when the backend reports a missing file: fs.ErrNotExist (local),
// *types.NoSuchKey or an HTTP 404 response error (S3, which answers GetObject
// on a missing key with 404). Any other error is returned unchanged.
func wrapNotFound(err error) error {
	var noSuchKey *types.NoSuchKey
	var resp interface{ HTTPStatusCode() int }
	if errors.Is(err, fs.ErrNotExist) || errors.As(err, &noSuchKey) ||
		(errors.As(err, &resp) && resp.HTTPStatusCode() == 404) {
		return toulminerrors.Wrap(404, "not_found", "file not found", err)
	}
	return err
}
