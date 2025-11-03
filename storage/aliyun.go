package storage

import (
	"log"
	"os"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

type AliyunUploader struct {
	client *oss.Client
	bucket string
}

func NewAliyunUploader(endpoint, accessKeyID, accessKeySecret, bucket string) (*AliyunUploader, error) {
	client, err := oss.New(endpoint, accessKeyID, accessKeySecret)
	if err != nil {
		return nil, err
	}
	return &AliyunUploader{client: client, bucket: bucket}, nil
}

func (a *AliyunUploader) UploadFile(filePath, objectKey string, storageClass StorageClass) (bool, error) {
	bucket, err := a.client.Bucket(a.bucket)
	if err != nil {
		return false, err
	}

	var options []oss.Option
	switch storageClass {
	case StorageClassArchive:
		options = append(options, oss.ObjectStorageClass(oss.StorageArchive))
	case StorageClassCold:
		options = append(options, oss.ObjectStorageClass(oss.StorageColdArchive))
	case StorageClassStandard:
		options = append(options, oss.ObjectStorageClass(oss.StorageStandard))
	default:
		options = append(options, oss.ObjectStorageClass(oss.StorageStandard))
	}

	file, err := os.Open(filePath)
	if err != nil {
		return false, err
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			log.Printf("failed to close file: %v", err)
		}
	}(file)

	err = bucket.PutObject(objectKey, file, options...)
	return err == nil, err
}
