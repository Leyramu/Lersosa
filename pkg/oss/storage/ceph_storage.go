/*
 * Copyright (c) 2026 Leyramu Group. All rights reserved.
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU Affero General Public License for more details.
 *
 * You should have received a copy of the GNU Affero General Public License
 * along with this program.  If not, see <https://www.gnu.org/licenses/>.
 *
 * This project (Lersosa), including its source code, documentation, and any associated materials, is the intellectual property of Leyramu. No part of this software may be reproduced, distributed, or transmitted in any form or by any means, including photocopying, recording, or other electronic or mechanical methods, without the prior written permission of the copyright owner, Miraitowa_zcx, except in the case of brief quotations embodied in critical reviews and certain other noncommercial uses permitted by copyright law.
 *
 * For inquiries related to licensing or usage outside the scope of this notice, please contact the copyright holder at 2038322151@qq.com.
 *
 * The author disclaims all warranties, express or implied, including but not limited to the warranties of merchantability and fitness for a particular purpose. Under no circumstances shall the author be liable for any special, incidental, indirect, or consequential damages arising from the use of this software.
 *
 * By using this project, users acknowledge and agree to abide by these terms and conditions.
 */

package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/leyramu/lersosa/pkg/oss/api"
	"github.com/leyramu/lersosa/pkg/oss/entity"
	pkgSnowflake "github.com/leyramu/lersosa/pkg/utils/snowflake"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go/middleware"
	smithyhttp "github.com/aws/smithy-go/transport/http"
)

const (
	defaultCephUploadTimeout   = 300 * time.Second
	defaultCephDownloadTimeout = 120 * time.Second
	defaultCephDeleteTimeout   = 30 * time.Second
	defaultCephPresignExpiry   = 7 * 24 * time.Hour // 7 天
)

// CephStorage Ceph 对象存储实现（S3 兼容协议）.
type CephStorage struct {
	api.BaseStorage
	client *s3.Client
}

// NewCephStorage 创建 Ceph 存储实例.
func NewCephStorage(fileInfo *entity.FileInfo, ossInfo *entity.OssInfo) (api.Storage, error) {
	if ossInfo == nil {
		return nil, errors.New("需要 ossInfo")
	}

	httpClient := &http.Client{
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 10,
			IdleConnTimeout:     90 * time.Second,
			TLSHandshakeTimeout: 10 * time.Second,
			DialContext: (&net.Dialer{
				Timeout:   30 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
		},
	}

	scheme := "http"
	if ossInfo.IsHTTPS {
		scheme = "https"
	}
	endpointText := strings.TrimSpace(ossInfo.Endpoint)
	if !strings.Contains(endpointText, "://") {
		endpointText = scheme + "://" + endpointText
	}
	endpoint, err := url.Parse(endpointText)
	if err != nil {
		return nil, fmt.Errorf("创建 Ceph 客户端失败: %w", err)
	}
	if endpoint.Scheme != scheme || endpoint.Hostname() == "" || (endpoint.Path != "" && endpoint.Path != "/") || endpoint.RawQuery != "" || endpoint.Fragment != "" || endpoint.User != nil {
		return nil, fmt.Errorf("创建 Ceph 客户端失败: 无效的 endpoint %s", ossInfo.Endpoint)
	}
	endpoint.Path = ""
	region := strings.TrimSpace(ossInfo.Region)
	if region == "" {
		region = "us-east-1"
	}
	pathStyle := true
	if ossInfo.PathStyleAccessEnabled != nil {
		pathStyle = *ossInfo.PathStyleAccessEnabled
	}
	client := s3.New(s3.Options{
		BaseEndpoint:                aws.String(endpoint.String()),
		Region:                      region,
		Credentials:                 credentials.NewStaticCredentialsProvider(ossInfo.AccessKey, ossInfo.SecretKey, ""),
		HTTPClient:                  httpClient,
		UsePathStyle:                pathStyle,
		DisableS3ExpressSessionAuth: aws.Bool(true),
		RequestChecksumCalculation:  aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation:  aws.ResponseChecksumValidationWhenRequired,
	})

	return &CephStorage{
		FileInfo: fileInfo, OssInfo: ossInfo,
		client: client,
	}, nil
}

// Upload 上传文件到 Ceph.
func (s *CephStorage) Upload() (*api.Result, error) {
	if s == nil || s.client == nil || s.OssInfo == nil || s.FileInfo == nil {
		return nil, errors.New("存储状态无效：缺少必填项")
	}

	bucket := strings.TrimSpace(s.OssInfo.BucketName)
	if bucket == "" {
		return nil, errors.New("桶名为空")
	}
	if s.FileInfo.Chuck == nil {
		return nil, errors.New("文件读取器无效")
	}
	if s.FileInfo.FileSize <= 0 {
		return nil, errors.New("文件大小必须大于0")
	}

	// 生成唯一对象键
	objectName := pkgSnowflake.Generate()
	ext := strings.ToLower(path.Ext(s.FileInfo.FileName))
	if ext == "" {
		ext = s.FileInfo.FileSuffix
	}
	objectKey := objectName + ext
	if prefix := strings.TrimSpace(s.OssInfo.Prefix); prefix != "" {
		objectKey = path.Join(prefix, objectKey)
	}

	ctx, cancel := context.WithTimeout(context.Background(), defaultCephUploadTimeout)
	defer cancel()

	// 幂等桶检查
	if err := s.ensureBucketExists(ctx, bucket); err != nil {
		return nil, fmt.Errorf("ensure bucket '%s' failed: %w", bucket, err)
	}

	// 上传文件
	_, err := transfermanager.New(s.client, func(options *transfermanager.Options) {
		options.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
		options.FailTimeout = defaultCephDeleteTimeout
	}).UploadObject(ctx, &transfermanager.UploadObjectInput{
		Bucket: aws.String(bucket), Key: aws.String(objectKey),
		Body:          &cephUploadReader{R: s.FileInfo.Chuck, N: s.FileInfo.FileSize},
		ContentLength: aws.Int64(s.FileInfo.FileSize), ContentType: aws.String(s.FileInfo.ContentType),
	})
	if err != nil {
		return nil, fmt.Errorf("上传 Ceph 对象失败: %w", err)
	}

	return &api.Result{
		ObjectKey:    objectKey,
		OriginalName: s.FileInfo.FileName,
		FileName:     objectName + ext,
		FileSuffix:   ext,
		URL:          buildS3AccessURL(s.OssInfo, bucket, objectKey),
		FileSize:     s.FileInfo.FileSize,
		ContentType:  s.FileInfo.ContentType,
		Service:      string(entity.TypeCeph),
	}, nil
}

// Download 从 Ceph 下载文件.
func (s *CephStorage) Download(objectKey string) (io.ReadCloser, error) {
	if s == nil || s.client == nil || s.OssInfo == nil {
		return nil, errors.New("存储状态无效：缺少必填项")
	}

	bucket := strings.TrimSpace(s.OssInfo.BucketName)
	if bucket == "" {
		return nil, errors.New("桶名为空")
	}
	objectKey = strings.TrimSpace(objectKey)
	if objectKey == "" {
		return nil, errors.New("对象键为空")
	}

	ctx, cancel := context.WithTimeout(context.Background(), defaultCephDownloadTimeout)
	// 注意：cancel 不在这里 defer，由调用方关闭 ReadCloser 时释放
	obj, err := s.client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(bucket), Key: aws.String(objectKey)})
	if err != nil {
		cancel()
		return nil, fmt.Errorf("下载 Ceph 对象失败: %w", err)
	}

	return &cancellableReadCloser{ReadCloser: obj.Body, cancel: cancel}, nil
}

// Delete 从 Ceph 删除文件.
func (s *CephStorage) Delete(objectKey string) error {
	if s == nil || s.client == nil || s.OssInfo == nil {
		return errors.New("存储状态无效：缺少必填项")
	}

	bucket := strings.TrimSpace(s.OssInfo.BucketName)
	if bucket == "" {
		return errors.New("桶名为空")
	}
	objectKey = strings.TrimSpace(objectKey)
	if objectKey == "" {
		return errors.New("对象键为空")
	}

	ctx, cancel := context.WithTimeout(context.Background(), defaultCephDeleteTimeout)
	defer cancel()

	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(bucket), Key: aws.String(objectKey)})
	if err != nil {
		return fmt.Errorf("删除 Ceph 对象失败: %w", err)
	}
	return nil
}

// PresignedURL 生成 Ceph 预签名访问 URL.
func (s *CephStorage) PresignedURL(objectKey string, expiry time.Duration) (string, error) {
	if s == nil || s.client == nil || s.OssInfo == nil {
		return "", errors.New("存储状态无效：缺少必填项")
	}

	bucket := strings.TrimSpace(s.OssInfo.BucketName)
	if bucket == "" {
		return "", errors.New("桶名为空")
	}
	objectKey = strings.TrimSpace(objectKey)
	if objectKey == "" {
		return "", errors.New("对象键为空")
	}
	if expiry <= 0 {
		expiry = defaultCephPresignExpiry
	}

	ctx, cancel := context.WithTimeout(context.Background(), defaultCephDeleteTimeout)
	defer cancel()

	if expiry < time.Second || expiry > 7*24*time.Hour {
		return "", errors.New("预签名有效期必须在1秒至7天之间")
	}
	options := s.client.Options()
	if domainURL, err := url.Parse(strings.TrimSpace(s.OssInfo.Domain)); err == nil && domainURL.Host != "" && (domainURL.Scheme == "http" || domainURL.Scheme == "https") {
		// 在签名前设置域名，保持现有对象路径和有效签名。
		options.APIOptions = append(options.APIOptions, func(stack *middleware.Stack) error {
			return stack.Finalize.Insert(middleware.FinalizeMiddlewareFunc("OSSStorageDomain", func(ctx context.Context, input middleware.FinalizeInput, next middleware.FinalizeHandler) (middleware.FinalizeOutput, middleware.Metadata, error) {
				request := input.Request.(*smithyhttp.Request)
				request.URL.Scheme = domainURL.Scheme
				request.URL.Host = domainURL.Host
				return next.HandleFinalize(ctx, input)
			}), "ResolveEndpointV2", middleware.After)
		})
	}
	presignedURL, err := s3.NewPresignClient(s3.New(options)).PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket), Key: aws.String(objectKey),
	}, func(options *s3.PresignOptions) { options.Expires = expiry })
	if err != nil {
		return "", fmt.Errorf("生成 Ceph 预签名 URL 失败: %w", err)
	}

	return presignedURL.URL, nil
}

// ---------- 内部辅助方法 ----------

func buildS3AccessURL(ossInfo *entity.OssInfo, bucket, objectKey string) string {
	if domain := strings.TrimSpace(ossInfo.Domain); domain != "" {
		return fmt.Sprintf("%s/%s/%s", strings.TrimSuffix(domain, "/"), bucket, objectKey)
	}

	scheme := "http"
	if ossInfo.IsHTTPS {
		scheme = "https"
	}
	endpoint := strings.TrimSuffix(strings.TrimSpace(ossInfo.Endpoint), "/")
	if strings.Contains(endpoint, "://") {
		return fmt.Sprintf("%s/%s/%s", endpoint, bucket, objectKey)
	}
	return fmt.Sprintf("%s://%s/%s/%s", scheme, endpoint, bucket, objectKey)
}

// cancellableReadCloser 包装 io.ReadCloser，关闭时同时取消 context.
type cancellableReadCloser struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (r *cancellableReadCloser) Close() error {
	err := r.ReadCloser.Close()
	r.cancel()
	return err
}

func (s *CephStorage) ensureBucketExists(ctx context.Context, bucket string) error {
	_, err := s.client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(bucket)})
	if err == nil {
		return nil
	}
	var responseError *smithyhttp.ResponseError
	if !errors.As(err, &responseError) || responseError.HTTPStatusCode() != http.StatusNotFound {
		return fmt.Errorf("检查桶存在情况: %w", err)
	}
	input := &s3.CreateBucketInput{Bucket: aws.String(bucket)}
	if region := s.client.Options().Region; region != "us-east-1" {
		input.CreateBucketConfiguration = &types.CreateBucketConfiguration{LocationConstraint: types.BucketLocationConstraint(region)}
	}
	if _, err := s.client.CreateBucket(ctx, input); err != nil {
		return fmt.Errorf("创建桶: %w", err)
	}
	return nil
}

type cephUploadReader struct {
	io.LimitedReader
}

func (r *cephUploadReader) Read(buffer []byte) (int, error) {
	n, err := r.LimitedReader.Read(buffer)
	if err == io.EOF && r.N > 0 {
		err = io.ErrUnexpectedEOF
	}
	return n, err
}
