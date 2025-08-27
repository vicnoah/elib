package xfile

import (
	"context"
	"io"

	"github.com/vicnoah/eminio"
	"github.com/minio/minio-go/v7"
)

// S3Options S3存储参数
type S3Options func(s3 *S3)

// S3 S3兼容存储操作
type S3 struct {
	mio              *eminio.Component
	bucketName       string
	autoCreateBucket bool
}

// WithS3AutoCreateBucket 自动创建存储桶
//
// 当存储桶为空时会自动创建
func WithS3AutoCreateBucket() S3Options {
	return func(s3 *S3) {
		s3.autoCreateBucket = true
	}
}

// WithS3BucketName 存储桶名称
func WithS3BucketName(bucketName string) S3Options {
	return func(s3 *S3) {
		s3.bucketName = bucketName
	}
}

// NewS3 初始化s3兼容存储
func NewS3(com *eminio.Component, opts ...S3Options) *S3 {
	s3 := &S3{
		mio: com,
	}

	for _, opt := range opts {
		opt(s3)
	}

	// 自动创建存储桶
	if s3.autoCreateBucket {
		ok, err := s3.mio.BucketExists(context.Background(), s3.bucketName)
		if err != nil {
			panic(err)
		}
		if !ok {
			if err = s3.mio.MakeBucket(context.Background(), s3.bucketName, ""); err != nil {
				panic(err)
			}
		}
	}

	return s3
}

// Upload 上传文件
func (s *S3) Upload(ctx context.Context, fileName string, reader io.Reader, size int64) (err error) {
	_, err = s.mio.Client().PutObject(ctx, s.bucketName, fileName, reader, size, minio.PutObjectOptions{})

	return
}

// Download 下载文件
func (s *S3) Download(ctx context.Context, fileName string) (obj *minio.Object, err error) {
	return s.mio.Client().GetObject(ctx, s.bucketName, fileName, minio.GetObjectOptions{})
}

// Remove 删除文件
func (s *S3) Remove(ctx context.Context, fileName string) error {
	return s.mio.Client().RemoveObject(ctx, s.bucketName, fileName, minio.RemoveObjectOptions{})
}
