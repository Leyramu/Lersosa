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

package render

import (
	"context"

	"github.com/leyramu/lersosa/pkg/log"
)

// Engine 代码生成渲染引擎，编排模板渲染与产物输出
type Engine struct {
	renderer *TemplateRenderer
	writer   *ArtifactWriter
	log      *log.Helper
}

// NewEngine 构造代码生成渲染引擎
func NewEngine(
	renderer *TemplateRenderer,
	writer *ArtifactWriter,
	logger log.Logger,
) *Engine {
	return &Engine{
		renderer: renderer,
		writer:   writer,
		log:      log.NewHelper(logger),
	}
}

// Preview 渲染全部制品供预览
func (engine *Engine) Preview(
	ctx context.Context,
	cfg TableConfig,
	columns []ColumnConfig,
	menuIDs []int64,
) (map[string]string, error) {
	data := new(RenderData).Compose(cfg, columns, menuIDs)
	return engine.renderFiles(ctx, data)
}

// Archive 渲染制品并打包为 zip
func (engine *Engine) Archive(
	ctx context.Context,
	cfg TableConfig,
	columns []ColumnConfig,
	menuIDs []int64,
) ([]byte, error) {
	files, err := engine.Preview(ctx, cfg, columns, menuIDs)
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, ErrEmptyOutputFiles
	}
	return engine.writer.Archive(ctx, files)
}

// Write 渲染制品并按基目录落盘
func (engine *Engine) Write(
	ctx context.Context,
	cfg TableConfig,
	columns []ColumnConfig,
	menuIDs []int64,
) ([]string, error) {
	data := new(RenderData).Compose(cfg, columns, menuIDs)
	files, err := engine.renderFiles(ctx, data)
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, ErrEmptyOutputFiles
	}
	engine.log.Debugf("模块 %s 落盘 %d 个产物到 %s", data.DomainName, len(files), data.OutputDir())
	return engine.writer.Write(ctx, data.OutputDir(), files)
}

// renderFiles 逐个渲染制品
func (engine *Engine) renderFiles(ctx context.Context, data *RenderData) (map[string]string, error) {
	if err := data.Validate(); err != nil {
		return nil, err
	}
	targets := data.Targets()
	files := make(map[string]string, len(targets))
	for _, target := range targets {
		content, err := engine.renderer.Render(ctx, target.Template, data)
		if err != nil {
			engine.log.Warnf("模板 %s 渲染失败: %v", target.Template, err)
			return nil, err
		}
		files[target.Path] = content
	}
	return files, nil
}
