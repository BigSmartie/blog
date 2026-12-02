package utils

import (
	"Blog-backend/global"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tencentyun/cos-go-sdk-v5"
)

func newCOSClient() (*cos.Client, string, string, error) {
	bucketName := strings.TrimSpace(global.Config.GetString("oss.bucket"))
	region := strings.TrimSpace(global.Config.GetString("oss.region"))
	secretID := strings.TrimSpace(global.Config.GetString("oss.secret_id"))
	secretKey := strings.TrimSpace(global.Config.GetString("oss.secret_key"))

	if bucketName == "" || region == "" || secretID == "" || secretKey == "" {
		return nil, "", "", fmt.Errorf("COS config incomplete (oss.bucket/region/secret_id/secret_key)")
	}

	u, err := url.Parse(fmt.Sprintf("https://%s.cos.%s.myqcloud.com", bucketName, region))
	if err != nil {
		return nil, "", "", err
	}
	b := &cos.BaseURL{BucketURL: u}
	client := cos.NewClient(b, &http.Client{
		Timeout: 120 * time.Second,
		Transport: &cos.AuthorizationTransport{
			SecretID:  secretID,
			SecretKey: secretKey,
		},
	})
	return client, bucketName, region, nil
}

// UploadToOSS 上传文件到腾讯云 (Multipart)
func UploadToOSS(file *multipart.FileHeader) (string, error) {
	f, err := file.Open()
	if err != nil {
		return "", err
	}
	defer func(f multipart.File) {
		err := f.Close()
		if err != nil {
			return
		}
	}(f)

	return UploadStreamToOSS(f, file.Filename)
}

// UploadStreamToOSS 上传流文件到腾讯云 (io.Reader)
func UploadStreamToOSS(file io.Reader, originalFilename string) (string, error) {
	client, bucketName, region, err := newCOSClient()
	if err != nil {
		return "", err
	}

	ext := filepath.Ext(originalFilename)
	name := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	key := fmt.Sprintf("uploads/%s/%s", time.Now().Format("2006-01"), name)

	_, err = client.Object.Put(context.Background(), key, file, nil)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("https://%s.cos.%s.myqcloud.com/%s", bucketName, region, key), nil
}

// UploadFileToCOS 上传本地文件到腾讯云 COS 指定 objectKey（用于数据库备份等）
func UploadFileToCOS(localPath, objectKey string) (string, error) {
	client, bucketName, region, err := newCOSClient()
	if err != nil {
		return "", err
	}

	f, err := os.Open(localPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	cleanKey := strings.TrimPrefix(strings.ReplaceAll(objectKey, "\\", "/"), "/")
	_, err = client.Object.Put(context.Background(), cleanKey, f, nil)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("https://%s.cos.%s.myqcloud.com/%s", bucketName, region, cleanKey), nil
}
