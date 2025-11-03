// storage/storage.go
package storage

type StorageClass string

const (
	StorageClassStandard StorageClass = "STANDARD"
	StorageClassArchive  StorageClass = "ARCHIVE"
	StorageClassCold     StorageClass = "COLD"
)

// Uploader 定义上传接口
type Uploader interface {
	UploadFile(filePath string, objectKey string, storageClass StorageClass) (bool, error)
}
