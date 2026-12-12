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

package convertor

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// aclPayload describes an exceptional mapping owned by the API generation config.
// Standard CRUD mappings continue to use type conventions without configuration.
type aclPayload struct {
	Source    string   `json:"source"`
	Target    string   `json:"target"`
	Function  string   `json:"function"`
	Flatten   string   `json:"flatten,omitempty"`
	Sources   []string `json:"sources,omitempty"`
	Arguments []string `json:"arguments,omitempty"`
	IDField   string   `json:"idField,omitempty"`
}

func loadACLPayloads(path string, pbRef, modelRef func(string) ACLStruct) ([]ACLPair, error) {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	var config struct {
		Conversions []aclPayload `json:"conversions"`
	}
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&config); err != nil {
		return nil, fmt.Errorf("ACL config %s: %w", path, err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return nil, fmt.Errorf("ACL config %s: expected one JSON object", path)
	}
	if len(config.Conversions) == 0 {
		return nil, fmt.Errorf("ACL config %s: no conversions declared", path)
	}
	resolve := func(name string, target bool) (ACLStruct, error) {
		if value, ok := strings.CutPrefix(name, "model/"); ok && token.IsIdentifier(value) {
			return modelRef(value), nil
		}
		if value, ok := strings.CutPrefix(name, "pb/"); ok && token.IsIdentifier(value) {
			return pbRef(value), nil
		}
		if parts := strings.Split(name, "/"); len(parts) == 3 && parts[0] != "" && parts[1] != "" && token.IsIdentifier("_"+parts[0]) && token.IsIdentifier("_"+parts[1]) && token.IsIdentifier(parts[2]) {
			return ACLStruct{Dir: filepath.Join("../../..", "api", parts[0], "service", parts[1], "v1"), Name: parts[2], Import: fmt.Sprintf("github.com/leyramu/lersosa/api/%s/service/%s/v1", parts[0], parts[1]), Alias: parts[0] + parts[1] + "v1"}, nil
		}
		if !token.IsIdentifier(name) {
			return ACLStruct{}, fmt.Errorf("ACL config %s: invalid type reference %q", path, name)
		}
		if target {
			return modelRef(name), nil
		}
		return pbRef(name), nil
	}
	pairs := make([]ACLPair, 0, len(config.Conversions))
	names := make(map[string]bool)
	for _, item := range config.Conversions {
		if !token.IsIdentifier(item.Function) || names[item.Function] {
			return nil, fmt.Errorf("ACL config %s: invalid or duplicate function %q", path, item.Function)
		}
		names[item.Function] = true
		source, err := resolve(item.Source, false)
		if err != nil {
			return nil, err
		}
		target, err := resolve(item.Target, true)
		if err != nil {
			return nil, err
		}
		pair := ACLPair{Source: source, Target: target, FuncName: item.Function, FlattenField: item.Flatten, ArgumentFields: item.Arguments, Overrides: map[string]ACLOverride{}}
		for _, name := range item.Sources {
			ref, err := resolve(name, false)
			if err != nil {
				return nil, err
			}
			pair.AdditionalSources = append(pair.AdditionalSources, ref)
		}
		if item.IDField != "" {
			pair.Overrides["ID"] = ACLOverride{SourceField: item.IDField, Expression: "strconv.FormatInt(src." + item.IDField + ", 10)"}
		}
		pairs = append(pairs, pair)
	}
	return pairs, nil
}
