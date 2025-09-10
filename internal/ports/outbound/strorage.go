package outbound

import "io"

type ObjectStorage interface {
	UploadObject(bucket, key string, body io.Reader) (string, error)
}
