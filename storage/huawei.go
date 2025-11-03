package storage

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-obs/obs"
)

type HuaweiUploader struct {
	client *obs.ObsClient
	bucket string
}

func NewHuaweiUploader(endpoint, accessKey, secretKey, bucket string) (*HuaweiUploader, error) {
	client, err := obs.New(accessKey, secretKey, endpoint)
	if err != nil {
		return nil, err
	}
	return &HuaweiUploader{client: client, bucket: bucket}, nil
}

func (h *HuaweiUploader) UploadFile(filePath, objectKey string, storageClass StorageClass) (bool, error) {
	input := &obs.PutFileInput{}
	input.Bucket = h.bucket
	input.Key = objectKey
	input.SourceFile = filePath

	switch storageClass {
	case StorageClassStandard:
		input.StorageClass = obs.StorageClassStandard
	case StorageClassArchive:
		input.StorageClass = obs.StorageClassDeepArchive
	case StorageClassCold:
		input.StorageClass = obs.StorageClassCold
	default:
		input.StorageClass = obs.StorageClassStandard
	}

	_, err := h.client.PutFile(input)
	return err == nil, err
}
