package storage

import (
	"context"
	"log"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type S3CompatibleUploader struct {
	client    *s3.Client
	bucket    string
	endpoint  string
	region    string
	accessKey string
	secretKey string
}

func NewS3CompatibleUploader(endpoint, region, accessKey, secretKey, bucket string) (*S3CompatibleUploader, error) {
	customResolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
		return aws.Endpoint{URL: endpoint}, nil
	})

	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion(region),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(accessKey, secretKey, "")),
		config.WithEndpointResolverWithOptions(customResolver),
	)
	if err != nil {
		return nil, err
	}

	return &S3CompatibleUploader{
		client: s3.NewFromConfig(cfg),
		bucket: bucket,
	}, nil
}

func (s *S3CompatibleUploader) UploadFile(filePath, objectKey string, storageClass StorageClass) (bool, error) {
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

	var sc types.StorageClass
	switch storageClass {
	case StorageClassStandard:
		sc = types.StorageClassStandard
	case StorageClassArchive:
		sc = types.StorageClassDeepArchive // 或根据厂商调整，如 "ARCHIVE"
	case StorageClassCold:
		sc = types.StorageClassSnow // 或 "COLD"
	default:
		sc = types.StorageClassStandard
	}

	_, err = s.client.PutObject(context.TODO(), &s3.PutObjectInput{
		Bucket:       aws.String(s.bucket),
		Key:          aws.String(objectKey),
		Body:         file,
		StorageClass: sc,
	})
	return err == nil, err
}
