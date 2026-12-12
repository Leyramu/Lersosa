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
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/leyramu/lersosa/pkg/log"
)

// 产物落盘权限
const (
	dirPerm  = 0o750
	filePerm = 0o640
)

// ArtifactWriter 产物输出器
type ArtifactWriter struct {
	log *log.Helper
}

// NewArtifactWriter 构造产物输出器
func NewArtifactWriter(logger log.Logger) *ArtifactWriter {
	return &ArtifactWriter{
		log: log.NewHelper(logger),
	}
}

// Archive 将制品集合打包为 zip 字节流
func (writer *ArtifactWriter) Archive(_ context.Context, files map[string]string) ([]byte, error) {
	paths, err := artifactPaths(files)
	if err != nil {
		return nil, err
	}
	buffer := &bytes.Buffer{}
	zipWriter := zip.NewWriter(buffer)
	for _, path := range paths {
		entry, createErr := zipWriter.Create(strings.ReplaceAll(path, "\\", "/"))
		if createErr != nil {
			return nil, fmt.Errorf("创建压缩包条目 %s 失败: %w", path, createErr)
		}
		if _, writeErr := entry.Write([]byte(files[path])); writeErr != nil {
			return nil, fmt.Errorf("写入压缩包条目 %s 失败: %w", path, writeErr)
		}
	}
	if err = zipWriter.Close(); err != nil {
		return nil, fmt.Errorf("关闭压缩包失败: %w", err)
	}
	writer.log.Debugf("产物已打包，共 %d 个条目", len(paths))
	return buffer.Bytes(), nil
}

// Write 将制品集合写入基目录
func (writer *ArtifactWriter) Write(_ context.Context, baseDir string, files map[string]string) ([]string, error) {
	if strings.TrimSpace(baseDir) == "" {
		return nil, fmt.Errorf("生成产物落盘缺少基目录")
	}
	paths, err := artifactPaths(files)
	if err != nil {
		return nil, err
	}
	written := make([]string, 0, len(paths))
	// 在创建任何文件前检查整个批次，避免后面的冲突造成部分落盘。
	for _, path := range paths {
		target, joinErr := safeJoin(baseDir, path)
		if joinErr != nil {
			return nil, joinErr
		}
		if err := rejectSymlinks(target); err != nil {
			return nil, err
		}
		if _, err := os.Lstat(target); err == nil {
			return nil, fmt.Errorf("产物已存在，拒绝覆盖: %s", path)
		} else if !os.IsNotExist(err) {
			return nil, err
		}
	}
	if err := os.MkdirAll(baseDir, dirPerm); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(baseDir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	for _, path := range paths {
		target, joinErr := safeJoin(baseDir, path)
		if joinErr != nil {
			return nil, joinErr
		}
		if err = root.MkdirAll(filepath.Dir(filepath.FromSlash(strings.ReplaceAll(path, "\\", "/"))), dirPerm); err != nil {
			return nil, fmt.Errorf("创建产物目录失败: %w", err)
		}
		if err = rejectSymlinks(target); err != nil {
			return nil, err
		}
		file, openErr := root.OpenFile(filepath.FromSlash(strings.ReplaceAll(path, "\\", "/")), os.O_WRONLY|os.O_CREATE|os.O_EXCL, filePerm)
		if openErr != nil {
			return nil, fmt.Errorf("创建产物 %s 失败: %w", path, openErr)
		}
		_, err = file.WriteString(files[path])
		closeErr := file.Close()
		if err != nil {
			return nil, fmt.Errorf("写入产物 %s 失败: %w", path, err)
		}
		if closeErr != nil {
			return nil, closeErr
		}
		written = append(written, target)
	}
	writer.log.Debugf("产物已落盘至 %s，共 %d 个文件", baseDir, len(written))
	return written, nil
}

// artifactPaths 返回排序后的制品路径清单
func artifactPaths(files map[string]string) ([]string, error) {
	if len(files) == 0 {
		return nil, ErrEmptyOutputFiles
	}
	paths := slices.Sorted(maps.Keys(files))
	canonical := make(map[string]bool, len(paths))
	for _, path := range paths {
		if strings.TrimSpace(path) == "" {
			return nil, ErrIncompleteRenderTarget
		}
		if _, err := safeJoin(".", path); err != nil {
			return nil, err
		}
		key := strings.ToLower(strings.ReplaceAll(path, "\\", "/"))
		if canonical[key] {
			return nil, fmt.Errorf("产物路径重复: %s", path)
		}
		canonical[key] = true
	}
	for key := range canonical {
		for parent := filepath.ToSlash(filepath.Dir(key)); parent != "."; parent = filepath.ToSlash(filepath.Dir(parent)) {
			if canonical[parent] {
				return nil, fmt.Errorf("产物文件与目录冲突: %s", parent)
			}
		}
	}
	return paths, nil
}

// safeJoin 拼接基目录与制品相对路径
func safeJoin(baseDir, path string) (string, error) {
	clean := strings.ReplaceAll(path, "\\", "/")
	if strings.TrimSpace(clean) != clean || clean == "." || strings.ContainsAny(clean, ":\x00") || filepath.IsAbs(clean) || strings.HasPrefix(clean, "/") {
		return "", fmt.Errorf("产物路径必须为工程相对路径: %s", path)
	}
	for segment := range strings.SplitSeq(clean, "/") {
		if segment == ".." || segment == "." || segment == "" || strings.TrimRight(segment, " .") != segment {
			return "", fmt.Errorf("产物路径不允许上跳目录: %s", path)
		}
		stem := strings.ToUpper(strings.SplitN(segment, ".", 2)[0])
		if stem == "CON" || stem == "PRN" || stem == "AUX" || stem == "NUL" || (len(stem) == 4 && (strings.HasPrefix(stem, "COM") || strings.HasPrefix(stem, "LPT")) && stem[3] >= '1' && stem[3] <= '9') {
			return "", fmt.Errorf("产物路径包含保留设备名: %s", path)
		}
	}
	target := filepath.Join(baseDir, filepath.FromSlash(clean))
	root, err := filepath.Abs(baseDir)
	if err != nil {
		return "", fmt.Errorf("解析基目录失败: %w", err)
	}
	resolved, err := filepath.Abs(target)
	if err != nil {
		return "", fmt.Errorf("解析产物路径失败: %w", err)
	}
	if resolved != root && !strings.HasPrefix(resolved, root+string(filepath.Separator)) {
		return "", fmt.Errorf("产物路径越出基目录: %s", path)
	}
	return target, nil
}

// rejectSymlinks 检查所有已存在父路径；包括输出根的父路径。
func rejectSymlinks(target string) error {
	absolute, err := filepath.Abs(target)
	if err != nil {
		return err
	}
	for current := absolute; ; current = filepath.Dir(current) {
		info, statErr := os.Lstat(current)
		if statErr != nil && !os.IsNotExist(statErr) {
			return statErr
		}
		if statErr == nil && info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("产物路径包含符号链接: %s", current)
		}
		if current != absolute && statErr == nil && !info.IsDir() {
			return fmt.Errorf("产物父路径不是目录: %s", current)
		}
		if parent := filepath.Dir(current); parent == current {
			return nil
		}
	}
}
