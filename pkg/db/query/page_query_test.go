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

package query

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
)

// TestPageQueryFields 钉死 PageQuery 的字段名与类型 供 mapper 与 exe 按此契约构造
func TestPageQueryFields(t *testing.T) {
	begin := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	q := PageQuery{
		Page:      3,
		PageSize:  10,
		BeginTime: begin,
		EndTime:   end,
		IDs:       []int64{1000000000000001, 1000000000000002},
	}
	if q.Page != 3 || q.PageSize != 10 {
		t.Fatalf("page fields mismatch: %+v", q)
	}
	if !q.BeginTime.Equal(begin) || !q.EndTime.Equal(end) {
		t.Fatalf("time fields mismatch: %+v", q)
	}
	if len(q.IDs) != 2 || q.IDs[0] != 1000000000000001 {
		t.Fatalf("ids fields mismatch: %+v", q)
	}
}

func TestTextSearchNormalizesAtPredicateBoundary(t *testing.T) {
	type predicate func(*sql.Selector)
	for _, text := range []string{"  AbC  ", "\u3000AbC\u00a0"} {
		for _, test := range []struct {
			condition *Cond[predicate]
			operator  string
			argument  string
		}{
			{New[predicate]().Text("name", text), "ILIKE", "%abc%"},
			{New[predicate]().OptText("name", &text), "ILIKE", "%abc%"},
			{New[predicate]().StrEq("name", text), "=", "AbC"},
			{New[predicate]().OptStrEq("name", &text), "=", "AbC"},
		} {
			selector := sql.Dialect(dialect.Postgres).Select("id").From(sql.Table("items"))
			for _, p := range test.condition.Preds() {
				p(selector)
			}
			statement, args := selector.Query()
			if !strings.Contains(statement, `"name" `+test.operator+` $1`) || len(args) != 1 || args[0] != test.argument {
				t.Fatalf("query=%s args=%v", statement, args)
			}
		}
	}
	for _, text := range []string{"", " \t\u3000 "} {
		if got := New[predicate]().Text("name", text).OptText("name", &text).StrEq("name", text).OptStrEq("name", &text).Preds(); len(got) != 0 {
			t.Fatalf("blank search created predicates: %d", len(got))
		}
	}
	if got := New[predicate]().OptText("name", nil).OptStrEq("name", nil).Preds(); len(got) != 0 {
		t.Fatalf("absent search created predicates: %d", len(got))
	}
}

func TestConditionsDoNotExposeBuiltinBusinessRules(t *testing.T) {
	type predicate func(*sql.Selector)
	if _, exists := reflect.TypeOf(New[predicate]()).MethodByName("BuiltinFallback"); exists {
		t.Fatal("builtin override rules belong to infrastructure mappers")
	}
}
