package storage

import (
	"log"
	"os"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
)

type SW3cloudUploader struct {
	bucket string
	client *s3.S3
}

func NewJdcloudUploader(endpoint, accessKeyID, accessKeySecret, bucket string) (*SW3cloudUploader, error) {
	creds := credentials.NewStaticCredentials(accessKeyID, accessKeySecret, "")
	_, err := creds.Get()

	config := &aws.Config{
		Region:      aws.String("cn-north-1"),
		Endpoint:    aws.String("s3.cn-north-1.jdcloud-oss.com"),
		DisableSSL:  aws.Bool(false),
		Credentials: creds,
	}

	client := s3.New(session.New(config))
	return &SW3cloudUploader{
		bucket: bucket,
		client: client,
	}, err
}
func (a *SW3cloudUploader) UploadFile(filePath, objectKey string, storageClass ObjectStorageClass) (bool, error) {
	// 打开本地文件
	file, err := os.Open(filePath)
	if err != nil {
		return false, err
	}
	defer func() {
		if err := file.Close(); err != nil {
			log.Printf("failed to close file: %v", err)
		}
	}()

	// 设置存储类型
	var storageClassStr string
	switch storageClass {
	case Archive:
		storageClassStr = "ARCHIVE"
	case Cold:
		storageClassStr = "COLD"
	case Standard:
		storageClassStr = "STANDARD"
	default:
		storageClassStr = "STANDARD"
	}

	// 上传文件到京东云对象存储
	_, err = a.client.PutObject(&s3.PutObjectInput{
		Bucket:       aws.String(a.bucket),
		Key:          aws.String(objectKey),
		Body:         file,
		StorageClass: aws.String(storageClassStr),
	})

	if err != nil {
		return false, err
	}

	return true, nil
}
