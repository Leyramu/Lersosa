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

package rpc

import (
	"context"
	"errors"
	"io"

	"google.golang.org/grpc"

	"github.com/leyramu/lersosa/pkg/log"
	"github.com/leyramu/lersosa/pkg/observability"

	v1 "github.com/leyramu/lersosa/api/resource/service/oss/v1"
	"github.com/leyramu/lersosa/app/resource/service/internal/adapter/oss/api"
	"github.com/leyramu/lersosa/app/resource/service/internal/adapter/oss/dto"
	"github.com/leyramu/lersosa/app/resource/service/internal/adapter/oss/dto/co"

	pkgException "github.com/leyramu/lersosa/pkg/exception/adapter"
)

// OssAdapter OSS业务适配器。
type OssAdapter struct {
	v1.UnimplementedOssServer
	service api.OssServiceI
	log     *log.Helper
}

// NewOssAdapter 构造OSS业务适配器。
func NewOssAdapter(service api.OssServiceI, logger log.Logger) *OssAdapter {
	return &OssAdapter{service: service, log: log.NewHelper(logger)}
}

// PageOss 查询OSS分页。
func (adapter *OssAdapter) PageOss(ctx context.Context, request *v1.OssPageRequest) (_result0 *v1.OssPageReply, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	qry := dto.NewPageOssQry(request)

	result, total, err := adapter.service.PageOss(ctx, qry)
	if err != nil {
		return nil, pkgException.ServiceError("查询OSS分页失败", err)
	}
	return co.NewPageOssReply(result, total), nil
}

// GetOss 查询OSS详情。
func (adapter *OssAdapter) GetOss(ctx context.Context, request *v1.OssGetRequest) (_result0 *v1.OssGetReply, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	qry := dto.NewGetOssQry(request)

	result, err := adapter.service.GetOss(ctx, qry)
	if err != nil {
		return nil, pkgException.ServiceError("查询OSS详情失败", err)
	}
	return co.NewGetOssReply(result), nil
}

// SaveOss 从首帧读取元数据，并将后续文件块交给现有保存命令。
func (adapter *OssAdapter) SaveOss(stream grpc.ClientStreamingServer[v1.OssSaveRequest, v1.OssSaveReply]) error {
	first, err := stream.Recv()
	if err != nil {
		return err
	}
	metadata := first.GetMetadata()
	if metadata == nil || metadata.GetFileSize() <= 0 || metadata.GetOriginalName() == "" {
		return pkgException.InvalidRequest("invalid OSS file metadata")
	}
	reader, writer := io.Pipe()
	cmd := dto.NewSaveOssCmd(first, reader)

	result := make(chan error, 1)
	go func() {
		err := adapter.service.SaveOss(stream.Context(), cmd)
		cause := err
		if cause == nil {
			cause = io.ErrClosedPipe
		}
		result <- errors.Join(err, reader.CloseWithError(cause))
	}()
	fail := func(cause error) error {
		closeErr := writer.CloseWithError(cause)
		return errors.Join(cause, closeErr, <-result)
	}
	var received int64
	// 最后一块在 EOF 与总长度校验后写入，避免存储提前完成。
	var pending []byte
	for {
		request, recvErr := stream.Recv()
		if errors.Is(recvErr, io.EOF) {
			if received != metadata.GetFileSize() {
				return fail(pkgException.InvalidRequest("file size does not match stream"))
			}
			if len(pending) > 0 {
				if _, err := writer.Write(pending); err != nil {
					return fail(err)
				}
			}
			closeErr := writer.Close()
			if err := errors.Join(closeErr, <-result); err != nil {
				return pkgException.ServiceError("保存OSS失败", err)
			}
			return stream.SendAndClose(&v1.OssSaveReply{})
		}
		if recvErr != nil {
			return fail(recvErr)
		}
		chunk, ok := request.GetPayload().(*v1.OssSaveRequest_Content)
		if !ok || len(chunk.Content) == 0 || int64(len(chunk.Content)) > metadata.GetFileSize()-received {
			return fail(pkgException.InvalidRequest("invalid OSS file chunk"))
		}
		received += int64(len(chunk.Content))
		if len(pending) > 0 {
			if _, err := writer.Write(pending); err != nil {
				return fail(err)
			}
		}
		pending = chunk.Content
	}
}

// ModifyOss 修改OSS。
func (adapter *OssAdapter) ModifyOss(ctx context.Context, request *v1.OssModifyRequest) (_result0 *v1.OssModifyReply, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	cmd := dto.NewModifyOssCmd(request)

	if err := adapter.service.ModifyOss(ctx, cmd); err != nil {
		return nil, pkgException.ServiceError("修改OSS失败", err)
	}
	return co.NewModifyOssReply(), nil
}

// RemoveOss 删除OSS。
func (adapter *OssAdapter) RemoveOss(ctx context.Context, request *v1.OssRemoveRequest) (_result0 *v1.OssRemoveReply, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	cmd := dto.NewRemoveOssCmd(request)

	if err := adapter.service.RemoveOss(ctx, cmd); err != nil {
		return nil, pkgException.ServiceError("删除OSS失败", err)
	}
	return co.NewRemoveOssReply(), nil
}
