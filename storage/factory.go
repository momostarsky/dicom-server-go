// Package storage provides a factory for creating cloud storage uploads.
package storage

import (
	"fmt"
	"os"
)

func NewUploaderFromEnv() (Uploader, error) {
	provider := os.Getenv("CLOUD_PROVIDER_NAME")
	if provider == "" {
		return nil, fmt.Errorf("CLOUD_PROVIDER_NAME environment variable not set")
	}

	switch provider {
	case "aliyun": //阿里云OSS
		return NewAliyunUploader(
			os.Getenv("ALIYUN_OSS_ENDPOINT"),
			os.Getenv("ALIYUN_ACCESS_KEY_ID"),
			os.Getenv("ALIYUN_ACCESS_KEY_SECRET"),
			os.Getenv("ALIYUN_OSS_BUCKET"),
		)
	case "huawei": //华为云OBS
		return NewHuaweiUploader(
			os.Getenv("HUAWEI_OBS_ENDPOINT"),
			os.Getenv("HUAWEI_ACCESS_KEY"),
			os.Getenv("HUAWEI_SECRET_KEY"),
			os.Getenv("HUAWEI_OBS_BUCKET"),
		)
	case "jdcloud": //京东云OBS
		return NewJdcloudUploader(
			os.Getenv("JD_CLOUD_ENDPOINT"),
			os.Getenv("JD_CLOUD_ACCESS_KEY"),
			os.Getenv("JD_CLOUD_SECRET_KEY"),
			os.Getenv("JD_CLOUD_BUCKET"),
		)
	case "ctyun": //天翼云(ctyun.cn)
		// 假设这些云兼容 S3
		return NewS3CompatibleUploader(
			os.Getenv("CTYUN_ENDPOINT"),
			os.Getenv("CTYUN_REGION"),
			os.Getenv("CTYUN_ACCESS_KEY"),
			os.Getenv("CTYUN_SECRET_KEY"),
			os.Getenv("CTYUN_BUCKET"),
		)
	case "union": //联通(ctyun.cn)
		// 假设这些云兼容 S3
		return NewS3CompatibleUploader(
			os.Getenv("UNION_ENDPOINT"),
			os.Getenv("UNION_REGION"),
			os.Getenv("UNION_ACCESS_KEY"),
			os.Getenv("UNION_SECRET_KEY"),
			os.Getenv("UNION_BUCKET"),
		)
	case "mobile": //移动云(ctyun.cn)
		// 假设这些云兼容 S3
		return NewS3CompatibleUploader(
			os.Getenv("MOBILE_ENDPOINT"),
			os.Getenv("MOBILE_REGION"),
			os.Getenv("MOBILE_ACCESS_KEY"),
			os.Getenv("MOBILE_SECRET_KEY"),
			os.Getenv("MOBILE_BUCKET"),
		)
	default:
		return nil, fmt.Errorf("unsupported cloud provider: %s", provider)
	}
}
