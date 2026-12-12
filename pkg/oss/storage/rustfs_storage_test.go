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
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/require"

	"github.com/leyramu/lersosa/pkg/oss/entity"
)

func TestNewRustFSStorage_DoesNotSendRegionAsSessionToken(t *testing.T) {
	var sessionToken string
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		sessionToken = request.Header.Get("X-Amz-Security-Token")
		writer.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	serverURL, err := url.Parse(server.URL)
	require.NoError(t, err)

	storage, err := NewRustFSStorage(nil, &entity.OssInfo{
		AccessKey:  "access-key",
		SecretKey:  "secret-key",
		BucketName: "lersosa",
		Endpoint:   serverURL.Host,
		Region:     "us-east-1",
	})
	require.NoError(t, err)

	rustfs, isRustFS := storage.(*RustFSStorage)
	require.True(t, isRustFS, "expected *RustFSStorage")
	_, err = rustfs.client.HeadBucket(context.Background(), &s3.HeadBucketInput{Bucket: aws.String("lersosa")})
	require.NoError(t, err)
	require.Empty(t, sessionToken, "region must not be sent as an AWS session token")
}

func TestRustFSStorageEndpoint(t *testing.T) {
	for _, endpoint := range []string{"storage.example.test", "https://storage.example.test", "storage.example.test/", "https://storage.example.test/"} {
		_, err := NewRustFSStorage(nil, &entity.OssInfo{Endpoint: endpoint, IsHTTPS: true})
		require.NoError(t, err, endpoint)
	}
	for _, endpoint := range []string{"", "http://storage.example.test", "https://storage.example.test/path", "https://user:password@storage.example.test", "storage.example.test?query=value"} {
		_, err := NewRustFSStorage(nil, &entity.OssInfo{Endpoint: endpoint, IsHTTPS: true})
		require.Error(t, err, endpoint)
	}
}

func TestRustFSUploadReturnsStorageProvider(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			_, _ = io.Copy(io.Discard, r.Body)
			w.Header().Set("ETag", `"etag"`)
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)
	endpoint, err := url.Parse(server.URL)
	require.NoError(t, err)
	file, err := entity.NewFileInfo(1, "candidate.bin", "bin", "application/octet-stream", strings.NewReader("x"))
	require.NoError(t, err)
	storage, err := NewRustFSStorage(file, &entity.OssInfo{
		ConfigKey: "candidate-files", BucketName: "lersosa", Endpoint: endpoint.Host,
		AccessKey: "access-key", SecretKey: "secret-key", Region: "us-east-1",
	})
	require.NoError(t, err)
	result, err := storage.Upload()
	require.NoError(t, err)
	require.Equal(t, "rustfs", result.Service)
}

func TestBuildS3AccessURL(t *testing.T) {
	tests := []struct {
		name string
		info entity.OssInfo
		want string
	}{
		{"custom domain", entity.OssInfo{Domain: " https://cdn.example.com/ "}, "https://cdn.example.com/bucket/path/file.txt"},
		{"https endpoint", entity.OssInfo{Endpoint: " storage.example.com ", IsHTTPS: true}, "https://storage.example.com/bucket/path/file.txt"},
		{"endpoint with scheme", entity.OssInfo{Endpoint: "https://storage.example.com/", IsHTTPS: true}, "https://storage.example.com/bucket/path/file.txt"},
		{"http endpoint", entity.OssInfo{Endpoint: " storage.example.com "}, "http://storage.example.com/bucket/path/file.txt"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, buildS3AccessURL(&tt.info, "bucket", "path/file.txt"))
		})
	}
}

func TestCancellableReadCloserCancelsAfterClose(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	reader := &cancellableReadCloser{ReadCloser: io.NopCloser(strings.NewReader("body")), cancel: cancel}

	require.NoError(t, reader.Close())
	require.ErrorIs(t, ctx.Err(), context.Canceled)
}

func TestRustFSStorageLifecycle(t *testing.T) {
	t.Run("rustfs", func(t *testing.T) {
		const payload = "object body"
		var uploaded string
		var deleted bool
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			require.Empty(t, r.Header.Get("X-Amz-Security-Token"), "region must not become a session token")
			require.Contains(t, r.Header.Get("Authorization"), "Credential=access-key/")
			switch r.Method {
			case http.MethodHead:
				require.Equal(t, "/bucket", r.URL.Path)
			case http.MethodPut:
				require.True(t, strings.HasPrefix(r.URL.Path, "/bucket/prefix/"))
				require.Equal(t, "application/octet-stream", r.Header.Get("Content-Type"))
				body, err := io.ReadAll(r.Body)
				require.NoError(t, err)
				uploaded = string(body)
				w.Header().Set("ETag", `"etag"`)
			case http.MethodGet:
				_, _ = io.WriteString(w, payload)
			case http.MethodDelete:
				deleted = true
				w.WriteHeader(http.StatusNoContent)
			default:
				t.Errorf("unexpected S3 request: %s %s", r.Method, r.URL)
				w.WriteHeader(http.StatusBadRequest)
			}
		}))
		t.Cleanup(server.Close)
		endpoint, err := url.Parse(server.URL)
		require.NoError(t, err)
		// Only expose Reader: uploads must also work with non-seekable input.
		file, err := entity.NewFileInfo(int64(len(payload)), "file.bin", ".bin", "application/octet-stream", struct{ io.Reader }{strings.NewReader(payload)})
		require.NoError(t, err)
		storage, err := NewRustFSStorage(file, &entity.OssInfo{
			BucketName: "bucket", Prefix: "prefix", Endpoint: endpoint.Host,
			AccessKey: "access-key", SecretKey: "secret-key", Region: "us-east-1",
		})
		require.NoError(t, err)
		result, err := storage.Upload()
		require.NoError(t, err)
		require.Equal(t, payload, uploaded)
		require.Equal(t, "rustfs", result.Service)
		require.Equal(t, int64(len(payload)), result.FileSize)
		reader, err := storage.Download(result.ObjectKey)
		require.NoError(t, err)
		body, err := io.ReadAll(reader)
		require.NoError(t, err)
		require.NoError(t, reader.Close())
		require.Equal(t, payload, string(body))
		require.NoError(t, storage.Delete(result.ObjectKey))
		require.True(t, deleted)
	})
}

func TestRustFSStorageBucketErrors(t *testing.T) {
	for _, status := range []int{http.StatusNotFound, http.StatusForbidden} {
		t.Run("rustfs/"+http.StatusText(status), func(t *testing.T) {
			var created bool
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodHead {
					w.WriteHeader(status)
					return
				}
				if r.Method == http.MethodPut && r.URL.Path == "/bucket" {
					created = true
				}
				if r.Method == http.MethodPut && r.URL.Path != "/bucket" {
					_, _ = io.Copy(io.Discard, r.Body)
					w.Header().Set("ETag", `"etag"`)
				}
			}))
			t.Cleanup(server.Close)
			endpoint, err := url.Parse(server.URL)
			require.NoError(t, err)
			file, err := entity.NewFileInfo(1, "file.bin", ".bin", "application/octet-stream", strings.NewReader("x"))
			require.NoError(t, err)
			storage, err := NewRustFSStorage(file, &entity.OssInfo{
				BucketName: "bucket", Endpoint: endpoint.Host,
				AccessKey: "access-key", SecretKey: "secret-key", Region: "us-east-1",
			})
			require.NoError(t, err)
			_, err = storage.Upload()
			if status == http.StatusNotFound {
				require.NoError(t, err)
				require.True(t, created)
			} else {
				require.Error(t, err)
				require.False(t, created)
			}
		})
	}
}

func TestRustFSStoragePresign(t *testing.T) {
	t.Run("rustfs", func(t *testing.T) {
		for _, pathStyle := range []bool{true, false} {
			info := &entity.OssInfo{
				BucketName: "bucket", Endpoint: "storage.example.test", IsHTTPS: true,
				AccessKey: "access-key", SecretKey: "secret-key", Region: "us-east-1",
				PathStyleAccessEnabled: &pathStyle,
			}
			storage, err := NewRustFSStorage(nil, info)
			require.NoError(t, err)
			signed, err := storage.PresignedURL("folder/object.bin", time.Minute)
			require.NoError(t, err)
			original, err := url.Parse(signed)
			require.NoError(t, err)
			if pathStyle {
				require.Equal(t, "storage.example.test", original.Host)
				require.Equal(t, "/bucket/folder/object.bin", original.Path)
			} else {
				require.Equal(t, "bucket.storage.example.test", original.Host)
				require.Equal(t, "/folder/object.bin", original.Path)
			}
			require.Equal(t, "60", original.Query().Get("X-Amz-Expires"))
			require.Empty(t, original.Query().Get("X-Amz-Security-Token"))
			info.Domain = "https://cdn.example.test"
			signed, err = storage.PresignedURL("folder/object.bin", time.Minute)
			require.NoError(t, err)
			custom, err := url.Parse(signed)
			require.NoError(t, err)
			require.Equal(t, "cdn.example.test", custom.Host)
			require.Equal(t, original.Path, custom.Path)
			require.Equal(t, "60", custom.Query().Get("X-Amz-Expires"))
			require.NotEqual(t, original.Query().Get("X-Amz-Signature"), custom.Query().Get("X-Amz-Signature"), "the custom host must participate in signing")
			info.Domain = "%"
			signed, err = storage.PresignedURL("folder/object.bin", time.Minute)
			require.NoError(t, err)
			fallback, err := url.Parse(signed)
			require.NoError(t, err)
			require.Equal(t, original.Host, fallback.Host)
			require.Equal(t, original.Path, fallback.Path)
			_, err = storage.PresignedURL("object.bin", 8*24*time.Hour)
			require.Error(t, err)
		}
	})
}

func TestRustFSStorageMultipartUpload(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(fmt.Sprintf("failure=%t", fail), func(t *testing.T) {
			const size = 17 * 1024 * 1024
			var uploaded atomic.Int64
			var completed, aborted atomic.Bool
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/xml")
				switch {
				case r.Method == http.MethodHead:
					w.WriteHeader(http.StatusOK)
				case r.Method == http.MethodPost && r.URL.Query().Has("uploads"):
					_, _ = io.WriteString(w, "<InitiateMultipartUploadResult><Bucket>bucket</Bucket><Key>object</Key><UploadId>test-upload</UploadId></InitiateMultipartUploadResult>")
				case r.Method == http.MethodPut && r.URL.Query().Has("partNumber"):
					if fail {
						w.WriteHeader(http.StatusBadRequest)
						_, _ = io.WriteString(w, "<Error><Code>InvalidRequest</Code><Message>part rejected</Message></Error>")
						return
					}
					n, err := io.Copy(io.Discard, r.Body)
					require.NoError(t, err)
					uploaded.Add(n)
					w.Header().Set("ETag", `"part-etag"`)
				case r.Method == http.MethodPost && r.URL.Query().Get("uploadId") == "test-upload":
					completed.Store(true)
					_, _ = io.Copy(io.Discard, r.Body)
					_, _ = io.WriteString(w, "<CompleteMultipartUploadResult><Bucket>bucket</Bucket><Key>object</Key><ETag>etag</ETag></CompleteMultipartUploadResult>")
				case r.Method == http.MethodDelete && r.URL.Query().Get("uploadId") == "test-upload":
					aborted.Store(true)
					w.WriteHeader(http.StatusNoContent)
				default:
					t.Errorf("unexpected multipart request: %s %s", r.Method, r.URL)
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			t.Cleanup(server.Close)
			endpoint, err := url.Parse(server.URL)
			require.NoError(t, err)
			file, err := entity.NewFileInfo(size, "file.bin", ".bin", "application/octet-stream", struct{ io.Reader }{strings.NewReader(strings.Repeat("x", size))})
			require.NoError(t, err)
			storage, err := NewRustFSStorage(file, &entity.OssInfo{
				BucketName: "bucket", Endpoint: endpoint.Host, Region: "us-east-1",
				AccessKey: "access-key", SecretKey: "secret-key",
			})
			require.NoError(t, err)
			_, err = storage.Upload()
			if fail {
				require.Error(t, err)
				require.True(t, aborted.Load())
				require.False(t, completed.Load())
			} else {
				require.NoError(t, err)
				require.Equal(t, int64(size), uploaded.Load())
				require.True(t, completed.Load())
				require.False(t, aborted.Load())
			}
		})
	}
}

func TestRustFSStorageUploadLength(t *testing.T) {
	for _, test := range []struct {
		name  string
		size  int64
		body  string
		want  string
		short bool
	}{
		{name: "short input", size: 3, body: "xy", short: true},
		{name: "long input", size: 2, body: "xyz", want: "xy"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var uploaded string
			var put bool
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodPut {
					put = true
					body, err := io.ReadAll(r.Body)
					require.NoError(t, err)
					uploaded = string(body)
					w.Header().Set("ETag", `"etag"`)
				}
			}))
			t.Cleanup(server.Close)
			endpoint, err := url.Parse(server.URL)
			require.NoError(t, err)
			file, err := entity.NewFileInfo(test.size, "file.bin", ".bin", "application/octet-stream", struct{ io.Reader }{strings.NewReader(test.body)})
			require.NoError(t, err)
			storage, err := NewRustFSStorage(file, &entity.OssInfo{
				BucketName: "bucket", Endpoint: endpoint.Host,
				AccessKey: "access-key", SecretKey: "secret-key", Region: "us-east-1",
			})
			require.NoError(t, err)
			_, err = storage.Upload()
			if test.short {
				require.ErrorIs(t, err, io.ErrUnexpectedEOF)
				require.False(t, put, "incomplete input must not be committed as an object")
			} else {
				require.NoError(t, err)
				require.Equal(t, test.want, uploaded)
			}
		})
	}
}
