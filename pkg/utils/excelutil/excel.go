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

package excelutil

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/go-viper/mapstructure/v2"
	"github.com/xuri/excelize/v2"
)

// ImportExcel 解码首张工作表，使用调用方的构造函数产生业务对象，不执行业务校验。
func ImportExcel[T any](file io.Reader, decode func(map[string]string) (T, error)) ([]T, error) {
	book, err := excelize.OpenReader(file, excelize.Options{UnzipSizeLimit: 64 << 20})
	if err != nil {
		return nil, fmt.Errorf("open Excel: %w", err)
	}
	defer func() { _ = book.Close() }()
	sheets := book.GetSheetList()
	if len(sheets) == 0 {
		return nil, errors.New("Excel worksheet is missing")
	}
	rows, err := book.GetRows(sheets[0], excelize.Options{RawCellValue: true})
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, errors.New("Excel header is missing")
	}
	headers := make([]string, len(rows[0]))
	seen := make(map[string]bool)
	for i, header := range rows[0] {
		key := fieldKey(header)
		if key == "" || seen[key] {
			return nil, errors.New("Excel headers must be nonempty and unique")
		}
		seen[key] = true
		headers[i] = key
	}
	var result []T
	for i, cells := range rows[1:] {
		values := make(map[string]string)
		for j, value := range cells {
			if j >= len(headers) {
				continue
			}
			cell, _ := excelize.CoordinatesToCellName(j+1, i+2)
			formula, err := book.GetCellFormula(sheets[0], cell)
			if err != nil || formula != "" {
				return nil, fmt.Errorf("Excel cell %s must contain a literal value", cell)
			}
			if strings.TrimSpace(value) != "" {
				values[headers[j]] = strings.TrimSpace(value)
			}
		}
		if len(values) == 0 {
			continue
		}
		item, err := decode(values)
		if err != nil {
			return nil, fmt.Errorf("Excel row %d: %w", i+2, err)
		}
		result = append(result, item)
	}
	if len(result) == 0 {
		return nil, errors.New("Excel contains no data rows")
	}
	return result, nil
}

// DecodeRow 将表头对应的字符串值转换为声明的数据结构，保留 int64 文本精度。
func DecodeRow[T any](values map[string]string) (*T, error) {
	result := new(T)
	decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		Result:           result,
		TagName:          "json",
		WeaklyTypedInput: true,
		ErrorUnused:      true,
		DecodeHook: mapstructure.ComposeDecodeHookFunc(
			mapstructure.StringToWeakSliceHookFunc(","),
			mapstructure.OrComposeDecodeHookFunc(
				mapstructure.StringToTimeHookFunc(time.RFC3339),
				mapstructure.StringToTimeHookFunc(time.DateTime),
				mapstructure.StringToTimeHookFunc(time.DateOnly),
			),
		),
		MatchName: func(key, field string) bool { return fieldKey(key) == fieldKey(field) },
	})
	if err != nil {
		return nil, err
	}
	if err := decoder.Decode(values); err != nil {
		return nil, errors.New("invalid Excel field value or mapping")
	}
	return result, nil
}
func fieldKey(header string) string {
	header = strings.TrimSpace(header)
	if start := strings.LastIndex(header, "("); start >= 0 && strings.HasSuffix(header, ")") {
		header = header[start+1 : len(header)-1]
	}
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(header), "_", ""))
}
