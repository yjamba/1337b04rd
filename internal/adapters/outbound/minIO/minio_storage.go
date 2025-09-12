package minio

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
)

type MinIO struct {
	client   *s3.S3
	endpoint string
}

func NewMinIO(endpoint, accessKey, secretKey string) *MinIO {
	sess := session.Must(session.NewSession(&aws.Config{
		Endpoint:         aws.String(endpoint),
		Region:           aws.String("us-east-1"),
		S3ForcePathStyle: aws.Bool(true),
		Credentials:      credentials.NewStaticCredentials(accessKey, secretKey, ""),
	}))
	return &MinIO{
		client:   s3.New(sess),
		endpoint: endpoint,
	}
}

func (m *MinIO) UploadObject(bucket, key string, body io.Reader) (string, error) {
	buf := new(bytes.Buffer)
	_, err := io.Copy(buf, body)
	if err != nil {
		return "", err
	}

	contentType := "application/octet-stream"
	if strings.HasSuffix(key, ".jpg") || strings.HasSuffix(key, ".jpeg") {
		contentType = "image/jpeg"
	} else if strings.HasSuffix(key, ".png") {
		contentType = "image/png"
	} else if strings.HasSuffix(key, ".gif") {
		contentType = "image/gif"
	}

	_, err = m.client.PutObject(&s3.PutObjectInput{
		Bucket:      aws.String(bucket),
		Key:         aws.String(key),
		Body:        bytes.NewReader(buf.Bytes()),
		ACL:         aws.String("public-read"),
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return "", err
	}

	// ПРАВИЛЬНЫЙ ФОРМАТ: http://endpoint/bucket/key
	// Для MinIO с path-style это корректный формат
	url := fmt.Sprintf("http://localhost:9000/%s/%s", bucket, key)

	fmt.Printf("Uploaded object: %s\n", url)
	return url, nil
}
