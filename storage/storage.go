// storage/storage.go
package storage

type ObjectStorageClass string

const (
	Standard ObjectStorageClass = "STANDARD"
	Archive  ObjectStorageClass = "ARCHIVE"
	Cold     ObjectStorageClass = "COLD"
)

// Uploader 定义上传接口
type Uploader interface {
	UploadFile(filePath string, objectKey string, storageClass ObjectStorageClass) (bool, error)
}
