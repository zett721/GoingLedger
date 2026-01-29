package main

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/tencentyun/cos-go-sdk-v5"
)

// COSOptions 存储 COS 配置
type COSOptions struct {
	SecretID  string
	SecretKey string
	BucketURL string // 例如 https://example-123456789.cos.ap-guangzhou.myqcloud.com
}

// GetCOSOptions 从偏好设置获取配置
func GetCOSOptions() COSOptions {
	return COSOptions{
		SecretID:  myApp.Preferences().StringWithFallback("cos_secret_id", ""),
		SecretKey: myApp.Preferences().StringWithFallback("cos_secret_key", ""),
		BucketURL: myApp.Preferences().StringWithFallback("cos_bucket_url", ""),
	}
}

// NewCOSClient 创建 COS 客户端
func NewCOSClient(opts COSOptions) (*cos.Client, error) {
	if opts.SecretID == "" || opts.SecretKey == "" || opts.BucketURL == "" {
		return nil, fmt.Errorf("COS 配置不完整")
	}

	u, err := url.Parse(opts.BucketURL)
	if err != nil {
		return nil, fmt.Errorf("无效的 Bucket URL: %v", err)
	}

	b := &cos.BaseURL{BucketURL: u}
	return cos.NewClient(b, &http.Client{
		Transport: &cos.AuthorizationTransport{
			SecretID:  opts.SecretID,
			SecretKey: opts.SecretKey,
		},
	}), nil
}

// UploadToCOS 上传所有数据文件
func UploadToCOS() error {
	opts := GetCOSOptions()
	client, err := NewCOSClient(opts)
	if err != nil {
		return err
	}

	files := []string{LedgerFileName, RulesFileName, QuickEntriesFileName}
	for _, f := range files {
		path := getStorePath(f)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			continue
		}

		// 上传文件
		_, err = client.Object.PutFromFile(context.Background(), f, path, nil)
		if err != nil {
			return fmt.Errorf("上传 %s 失败: %v", f, err)
		}
	}

	myApp.Preferences().SetString("last_sync_time", time.Now().Format("2006-01-02 15:04:05"))
	myApp.Preferences().SetString("last_sync_status", "上传成功")
	return nil
}

// DownloadFromCOS 从 COS 下载所有数据文件
func DownloadFromCOS() error {
	opts := GetCOSOptions()
	client, err := NewCOSClient(opts)
	if err != nil {
		return err
	}

	files := []string{LedgerFileName, RulesFileName, QuickEntriesFileName}
	for _, f := range files {
		path := getStorePath(f)

		// 下载文件
		_, err = client.Object.GetToFile(context.Background(), f, path, nil)
		if err != nil {
			// 如果 COS 上没有该文件，跳过
			if cos.IsNotFoundError(err) {
				continue
			}
			return fmt.Errorf("下载 %s 失败: %v", f, err)
		}
	}

	myApp.Preferences().SetString("last_sync_time", time.Now().Format("2006-01-02 15:04:05"))
	myApp.Preferences().SetString("last_sync_status", "下载成功")
	return nil
}

// TestCOSConnection 测试 COS 连接
func TestCOSConnection(opts COSOptions) error {
	client, err := NewCOSClient(opts)
	if err != nil {
		return err
	}

	// 尝试列出存储桶中的一个对象作为测试
	opt := &cos.BucketGetOptions{
		Prefix:  "test_connection",
		MaxKeys: 1,
	}
	_, _, err = client.Bucket.Get(context.Background(), opt)
	return err
}
