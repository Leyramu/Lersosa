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

package resource

import (
	"context"
	"io"

	ossV1 "github.com/leyramu/lersosa/api/resource/service/oss/v1"
)

// OssClient Resource Oss gRPC 客户端封装。
type OssClient struct {
	client ossV1.OssClient
}

// NewOssClient 构造 Resource Oss 客户端。
func NewOssClient(client ossV1.OssClient) *OssClient {
	return &OssClient{client: client}
}

// PageOss 调用 Resource Oss 服务。
func (client *OssClient) PageOss(ctx context.Context, request *ossV1.OssPageRequest) (*ossV1.OssPageReply, error) {
	return client.client.PageOss(ctx, request)
}

// GetOss 调用 Resource Oss 服务。
func (client *OssClient) GetOss(ctx context.Context, request *ossV1.OssGetRequest) (*ossV1.OssGetReply, error) {
	return client.client.GetOss(ctx, request)
}

// SaveOss 调用 Resource Oss 服务。
func (client *OssClient) SaveOss(ctx context.Context, request *ossV1.OssSaveRequest, content io.Reader) (*ossV1.OssSaveReply, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stream, err := client.client.SaveOss(ctx)
	if err != nil {
		return nil, err
	}
	if err := stream.Send(request); err != nil {
		return nil, err
	}
	buf := make([]byte, 256*1024)
	for {
		n, readErr := content.Read(buf)
		if n > 0 {
			if err := stream.Send(&ossV1.OssSaveRequest{Payload: &ossV1.OssSaveRequest_Content{Content: buf[:n]}}); err != nil {
				return nil, err
			}
		}
		if readErr == io.EOF {
			return stream.CloseAndRecv()
		}
		if readErr != nil {
			return nil, readErr
		}
	}
}

// ModifyOss 调用 Resource Oss 服务。
func (client *OssClient) ModifyOss(ctx context.Context, request *ossV1.OssModifyRequest) (*ossV1.OssModifyReply, error) {
	return client.client.ModifyOss(ctx, request)
}

// RemoveOss 调用 Resource Oss 服务。
func (client *OssClient) RemoveOss(ctx context.Context, request *ossV1.OssRemoveRequest) (*ossV1.OssRemoveReply, error) {
	return client.client.RemoveOss(ctx, request)
}
