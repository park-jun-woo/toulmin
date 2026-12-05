//ff:func feature=file type=util control=sequence
//ff:what TestS3FileDelete — DELETEs /bucket/key; an S3 error response passes through
package file

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestS3FileDelete(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/bkt/a.txt" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()
	f := NewS3File(newTestS3Client(srv.URL), "bkt")
	if err := f.Delete(context.Background(), "a.txt"); err != nil {
		t.Fatal(err)
	}
	if err := f.Delete(context.Background(), "other.txt"); err == nil {
		t.Fatal("403: want error")
	}
}
