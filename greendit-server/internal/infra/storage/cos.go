// Package storage 提供云存储服务功能
// 这个包封装了腾讯云COS（Cloud Object Storage）的操作
// 主要用于处理文件的上传、删除和URL生成等功能
package storage

import (
	"context"  // 用于控制请求的上下文，比如超时控制
	"fmt"      // 用于字符串格式化
	"io"       // 用于输入输出操作，比如文件流
	"net/http" // HTTP客户端，用于发送网络请求
	"net/url"  // URL解析和构造
	"strings"  // 字符串处理工具

	"greendit-server/internal/infra/config" // 引入配置包

	"github.com/tencentyun/cos-go-sdk-v5" // 腾讯云COS的Go语言SDK
)

// COSStorage COS存储服务结构体
// 这个结构体封装了与腾讯云COS交互所需的所有信息
type COSStorage struct {
	client *cos.Client // COS客户端，用于与腾讯云API通信
	bucket string      // 存储桶名称，相当于一个大的文件夹
	domain string      // 自定义域名，用于访问文件（可选）
}

// NewCOSStorage 创建新的COS存储服务实例
// 这个函数是构造函数，用来初始化COS客户端
// 参数：cfg - COS配置信息（包含密钥、存储桶名称等）
// 返回：COSStorage实例指针和错误信息
func NewCOSStorage(cfg *config.COSConfig) (*COSStorage, error) {
	// 验证配置的完整性 - 这些字段都是必需的
	if cfg.SecretID == "" || cfg.SecretKey == "" || cfg.Bucket == "" {
		return nil, fmt.Errorf("COS配置不完整: SecretID, SecretKey, Bucket 都是必需的")
	}

	// 构造COS存储桶的访问URL
	// 格式：https://存储桶Name.cos.地域.myqcloud.com
	u, _ := url.Parse(fmt.Sprintf("https://%s.cos.%s.myqcloud.com", cfg.Bucket, cfg.Region))

	// 构造COS服务的基础URL
	// 格式：https://cos.地域.myqcloud.com
	su, _ := url.Parse(fmt.Sprintf("https://cos.%s.myqcloud.com", cfg.Region))

	// 创建基础URL配置
	b := &cos.BaseURL{
		BucketURL:  u,  // 存储桶URL，用于文件操作
		ServiceURL: su, // 服务URL，用于管理操作
	}

	// 创建COS客户端，配置认证信息
	client := cos.NewClient(b, &http.Client{
		Transport: &cos.AuthorizationTransport{
			SecretID:  cfg.SecretID,  // 腾讯云SecretID，相当于用户名
			SecretKey: cfg.SecretKey, // 腾讯云SecretKey，相当于密码
		},
	})

	// 返回配置好的COSStorage实例
	return &COSStorage{
		client: client,     // COS客户端
		bucket: cfg.Bucket, // 存储桶名称
		domain: cfg.Domain, // 自定义域名（可选）
	}, nil
}

// UploadFile 上传文件到COS（可以上传任何类型的文件）
// 这个函数将文件流上传到腾讯云COS，并返回可访问的URL
// 参数：
//
//	ctx - 上下文，用于控制请求超时等
//	key - 文件在COS中的路径和名称，比如 "images/user_1/123456789_abcd1234.jpg"
//	reader - 文件内容的读取器，可以是文件流或内存中的数据
//
// ContentType - 文件的MIME类型，比如 "image/jpeg" 或 "application/pdf"
//
// 返回：文件的访问URL和可能的错误
func (s *COSStorage) UploadFile(ctx context.Context, key string, reader io.Reader, contentType string) (string, error) {
	// 配置上传选项
	opt := &cos.ObjectPutOptions{
		// 设置文件的HTTP头信息
		ObjectPutHeaderOptions: &cos.ObjectPutHeaderOptions{
			ContentType: contentType, // 告诉浏览器这是什么类型的文件
		},
		// 设置访问控制列表（ACL）
		ACLHeaderOptions: &cos.ACLHeaderOptions{
			XCosACL: "public-read", // 设置为公共读取，任何人都可以通过URL访问文件
		},
	}

	// 执行上传操作
	_, err := s.client.Object.Put(ctx, key, reader, opt)
	if err != nil {
		return "", fmt.Errorf("上传文件到COS失败: %v", err)
	}

	// 上传成功后，生成并返回文件的访问URL
	return s.getFileURL(key), nil
}

// getFileURL 生成文件的访问URL
// 这个函数根据文件的key（路径）生成完整的URL，User可以通过这个URL访问文件
// 参数：key - 文件在COS中的路径，比如 "images/user_1/123456789_abcd1234.jpg"
// 返回：完整的文件访问URL
func (s *COSStorage) getFileURL(key string) string {
	// 如果配置了自定义域名，则使用自定义域名
	if s.domain != "" {
		// 检查域名是否已经包含http(s)协议
		if strings.HasPrefix(s.domain, "http") {
			return fmt.Sprintf("%s/%s", s.domain, key)
		}
		// 如果没有协议，则添加https
		return fmt.Sprintf("https://%s/%s", s.domain, key)
	}

	// 如果没有自定义域名，则使用腾讯云默认域名
	// 格式：https://存储桶Name.cos.地域.myqcloud.com/文件路径
	return fmt.Sprintf("https://%s.cos.ap-beijing.myqcloud.com/%s", s.bucket, key)
}

// DeleteFile 从COS删除文件
// 这个函数用于删除存储在腾讯云COS中的文件
// 参数：
//
//	ctx - 上下文，用于控制请求超时等
//	key - 要删除的文件的路径，比如 "images/user_1/123456789_abcd1234.jpg"
//
// 返回：可能的错误信息
func (s *COSStorage) DeleteFile(ctx context.Context, key string) error {
	// 调用COS API删除文件
	_, err := s.client.Object.Delete(ctx, key)
	if err != nil {
		return fmt.Errorf("删除COS文件失败: %v", err)
	}
	return nil
}
