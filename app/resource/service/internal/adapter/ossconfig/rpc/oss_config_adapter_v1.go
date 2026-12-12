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
	"google.golang.org/grpc"
	"io"

	"github.com/leyramu/lersosa/pkg/log"
	"github.com/leyramu/lersosa/pkg/observability"

	v1 "github.com/leyramu/lersosa/api/resource/service/ossconfig/v1"
	"github.com/leyramu/lersosa/app/resource/service/internal/adapter/ossconfig/api"
	"github.com/leyramu/lersosa/app/resource/service/internal/adapter/ossconfig/dto"
	"github.com/leyramu/lersosa/app/resource/service/internal/adapter/ossconfig/dto/co"

	pkgException "github.com/leyramu/lersosa/pkg/exception/adapter"
)

// OssConfigAdapter OSS配置业务适配器。
type OssConfigAdapter struct {
	v1.UnimplementedOssConfigServer
	service api.OssConfigServiceI
	log     *log.Helper
}

// NewOssConfigAdapter 构造OSS配置业务适配器。
func NewOssConfigAdapter(service api.OssConfigServiceI, logger log.Logger) *OssConfigAdapter {
	return &OssConfigAdapter{service: service, log: log.NewHelper(logger)}
}

func (adapter *OssConfigAdapter) PageOssConfig(ctx context.Context, request *v1.OssConfigPageRequest) (_result0 *v1.OssConfigPageReply, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	qry := dto.NewPageOssConfigQry(request)

	result, total, err := adapter.service.PageOssConfig(ctx, qry)
	if err != nil {
		return nil, pkgException.ServiceError("查询OSS配置分页失败", err)
	}
	return co.NewPageOssConfigReply(result, total), nil
}

func (adapter *OssConfigAdapter) GetOssConfig(ctx context.Context, request *v1.OssConfigGetRequest) (_result0 *v1.OssConfigGetReply, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	qry := dto.NewGetOssConfigQry(request)

	result, err := adapter.service.GetOssConfig(ctx, qry)
	if err != nil {
		return nil, pkgException.ServiceError("查询OSS配置详情失败", err)
	}
	return co.NewGetOssConfigReply(result), nil
}

func (adapter *OssConfigAdapter) GetDefaultOssConfig(ctx context.Context, request *v1.OssConfigGetDefaultRequest) (_result0 *v1.OssConfigGetDefaultReply, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	qry := dto.NewGetDefaultOssConfigQry(request)

	result, err := adapter.service.GetDefaultOssConfig(ctx, qry)
	if err != nil {
		return nil, pkgException.ServiceError("查询默认OSS配置失败", err)
	}
	return co.NewGetDefaultOssConfigReply(result), nil
}

func (adapter *OssConfigAdapter) SaveOssConfig(ctx context.Context, request *v1.OssConfigSaveRequest) (_result0 *v1.OssConfigSaveReply, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	cmd := dto.NewSaveOssConfigCmd(request)

	if err := adapter.service.SaveOssConfig(ctx, cmd); err != nil {
		return nil, pkgException.ServiceError("保存OSS配置失败", err)
	}
	return co.NewSaveOssConfigReply(), nil
}

// ImportOssConfig 接收OSS配置模板文件流。
func (adapter *OssConfigAdapter) ImportOssConfig(stream grpc.ClientStreamingServer[v1.OssConfigImportRequest, v1.OssConfigImportReply]) error {
	first, err := stream.Recv()
	if err != nil {
		return err
	}
	metadata := first.GetMetadata()
	if metadata == nil || metadata.GetFileSize() <= 0 || metadata.GetOriginalName() == "" {
		return pkgException.InvalidRequest("invalid OSS配置导入 file metadata")
	}
	reader, writer := io.Pipe()
	cmd := dto.NewImportOssConfigCmd(reader)

	result := make(chan error, 1)
	go func() {
		err := adapter.service.ImportOssConfig(stream.Context(), cmd)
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
				return pkgException.ServiceError("保存OSS配置导入失败", err)
			}
			return stream.SendAndClose(&v1.OssConfigImportReply{})
		}
		if recvErr != nil {
			return fail(recvErr)
		}
		chunk, ok := request.GetPayload().(*v1.OssConfigImportRequest_Content)
		if !ok || len(chunk.Content) == 0 || int64(len(chunk.Content)) > metadata.GetFileSize()-received {
			return fail(pkgException.InvalidRequest("invalid OSS配置导入 file chunk"))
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

func (adapter *OssConfigAdapter) ModifyOssConfig(ctx context.Context, request *v1.OssConfigModifyRequest) (_result0 *v1.OssConfigModifyReply, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	cmd := dto.NewModifyOssConfigCmd(request)

	if err := adapter.service.ModifyOssConfig(ctx, cmd); err != nil {
		return nil, pkgException.ServiceError("修改OSS配置失败", err)
	}
	return co.NewModifyOssConfigReply(), nil
}

func (adapter *OssConfigAdapter) RemoveOssConfig(ctx context.Context, request *v1.OssConfigRemoveRequest) (_result0 *v1.OssConfigRemoveReply, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	cmd := dto.NewRemoveOssConfigCmd(request)

	if err := adapter.service.RemoveOssConfig(ctx, cmd); err != nil {
		return nil, pkgException.ServiceError("删除OSS配置失败", err)
	}
	return co.NewRemoveOssConfigReply(), nil
}
