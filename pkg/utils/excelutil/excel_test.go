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
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

func TestDecodeRowPreservesOptionalTimesAcrossTemplateFormats(t *testing.T) {
	type record struct {
		ExpireTime *time.Time `json:"expire_time"`
	}
	for _, value := range []string{"2026-12-12T14:30:00Z", "2026-12-12 14:30:00", "2026-12-12"} {
		got, err := DecodeRow[record](map[string]string{"expiretime": value})
		if err != nil || got.ExpireTime == nil || got.ExpireTime.Year() != 2026 {
			t.Fatalf("time %q did not decode: %v", value, err)
		}
	}
	got, err := DecodeRow[record](map[string]string{})
	if err != nil || got.ExpireTime != nil {
		t.Fatal("empty optional date changed")
	}
	if _, err := DecodeRow[record](map[string]string{"expiretime": "invalid"}); err == nil {
		t.Fatal("invalid date accepted")
	}
}

func TestImportExcelReadsExistingTemplateHeadersAndKeepsIDPrecision(t *testing.T) {
	book := excelize.NewFile()
	defer func() { _ = book.Close() }()
	for cell, value := range map[string]string{"A1": "账号 (userName)", "B1": "部门 (deptId)", "C1": "角色 (roleIds)", "A2": "alice", "B2": "315428890103255287", "C2": "315428890103255288,315428890103255289", "A4": "bob"} {
		if err := book.SetCellStr("Sheet1", cell, value); err != nil {
			t.Fatal(err)
		}
	}
	file, err := book.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	type user struct {
		UserName string
		DeptID   *int64
		RoleIDs  []int64
	}
	users, err := ImportExcel(file, DecodeRow[user])
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 2 || users[0].UserName != "alice" || *users[0].DeptID != 315428890103255287 || len(users[0].RoleIDs) != 2 || users[0].RoleIDs[1] != 315428890103255289 || users[1].UserName != "bob" || users[1].DeptID != nil {
		t.Fatalf("template data or exact IDs changed: %+v", users)
	}
}

func TestImportExcelRejectsCorruptFilesAndLiteralConversionErrors(t *testing.T) {
	if _, err := ImportExcel(bytes.NewBufferString("not xlsx"), DecodeRow[struct{ Name string }]); err == nil {
		t.Fatal("corrupt workbook accepted")
	}
	if _, err := DecodeRow[struct{ ID int64 }](map[string]string{"id": "900719925474099300000"}); err == nil || strings.Contains(err.Error(), "900719925474099300000") {
		t.Fatalf("invalid ID accepted or input leaked: %v", err)
	}
}

func TestDecodeRowUsesJSONNamesWithoutChangingStringNumbers(t *testing.T) {
	value, err := DecodeRow[struct {
		Account string `json:"user_name"`
		Phone   string `json:"phone_number"`
		ID      int64  `json:"user_id"`
	}](map[string]string{"userName": "alice", "phone_number": "013800000000", "user_id": "315428890103255287"})
	if err != nil || value.Account != "alice" || value.Phone != "013800000000" || value.ID != 315428890103255287 {
		t.Fatalf("JSON field mapping or exact text changed: %+v %v", value, err)
	}
}

func TestImportExcelRejectsFormulaCellsAndEmptyWorkbooks(t *testing.T) {
	book := excelize.NewFile()
	defer func() { _ = book.Close() }()
	for cell, value := range map[string]string{"A1": "Name", "B1": "Other", "B2": "data"} {
		if err := book.SetCellStr("Sheet1", cell, value); err != nil {
			t.Fatal(err)
		}
	}
	if err := book.SetCellFormula("Sheet1", "A2", `"formula"`); err != nil {
		t.Fatal(err)
	}
	file, err := book.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ImportExcel(file, DecodeRow[struct{ Name, Other string }]); err == nil {
		t.Fatal("formula cell accepted as import data")
	}
	empty := excelize.NewFile()
	defer func() { _ = empty.Close() }()
	if err := empty.SetCellStr("Sheet1", "A1", "Name"); err != nil {
		t.Fatal(err)
	}
	file, err = empty.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ImportExcel(file, DecodeRow[struct{ Name string }]); err == nil {
		t.Fatal("header-only workbook accepted")
	}
}
