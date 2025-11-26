package storage

import (
	"context"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"b2b-website/internal/config"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

var Client *minio.Client
var BucketName string

// InitMinIO 初始化MinIO客户端
func InitMinIO(cfg *config.MinIOConfig) (*minio.Client, error) {
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create minio client: %w", err)
	}

	// 确保bucket存在
	ctx := context.Background()
	exists, err := client.BucketExists(ctx, cfg.Bucket)
	if err != nil {
		return nil, err
	}

	if !exists {
		err = client.MakeBucket(ctx, cfg.Bucket, minio.MakeBucketOptions{})
		if err != nil {
			return nil, fmt.Errorf("failed to create bucket: %w", err)
		}
		log.Printf("Created bucket: %s\n", cfg.Bucket)

		// 设置bucket策略为公开读取
		policy := fmt.Sprintf(`{
			"Version": "2012-10-17",
			"Statement": [{
				"Effect": "Allow",
				"Principal": {"AWS": ["*"]},
				"Action": ["s3:GetObject"],
				"Resource": ["arn:aws:s3:::%s/*"]
			}]
		}`, cfg.Bucket)
		err = client.SetBucketPolicy(ctx, cfg.Bucket, policy)
		if err != nil {
			log.Printf("Warning: failed to set bucket policy: %v\n", err)
		}
	}

	Client = client
	BucketName = cfg.Bucket
	return client, nil
}

// UploadFile 上传文件
func UploadFile(file *multipart.FileHeader, folder string) (string, error) {
	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	// 生成唯一文件名
	ext := filepath.Ext(file.Filename)
	filename := fmt.Sprintf("%s/%d%s", folder, time.Now().UnixNano(), ext)

	// 获取content type
	contentType := file.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	_, err = Client.PutObject(
		context.Background(),
		BucketName,
		filename,
		src,
		file.Size,
		minio.PutObjectOptions{ContentType: contentType},
	)
	if err != nil {
		return "", fmt.Errorf("failed to upload file: %w", err)
	}

	return filename, nil
}

// UploadReader 从Reader上传
func UploadReader(reader io.Reader, filename string, size int64, contentType string) (string, error) {
	_, err := Client.PutObject(
		context.Background(),
		BucketName,
		filename,
		reader,
		size,
		minio.PutObjectOptions{ContentType: contentType},
	)
	if err != nil {
		return "", fmt.Errorf("failed to upload file: %w", err)
	}
	return filename, nil
}

// DeleteFile 删除文件
func DeleteFile(filename string) error {
	return Client.RemoveObject(
		context.Background(),
		BucketName,
		filename,
		minio.RemoveObjectOptions{},
	)
}

// GetFileURL 获取文件URL
func GetFileURL(filename string, cfg *config.MinIOConfig) string {
	if filename == "" {
		return ""
	}
	// 如果配置了公开访问URL，使用它
	if cfg.PublicURL != "" {
		return fmt.Sprintf("%s/%s/%s", cfg.PublicURL, BucketName, filename)
	}
	// 否则使用内部endpoint
	protocol := "http"
	if cfg.UseSSL {
		protocol = "https"
	}
	return fmt.Sprintf("%s://%s/%s/%s", protocol, cfg.Endpoint, BucketName, filename)
}

// IsImage 检查是否为图片
func IsImage(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	imageExts := []string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".svg"}
	for _, e := range imageExts {
		if ext == e {
			return true
		}
	}
	return false
}
