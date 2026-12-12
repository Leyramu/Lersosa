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

package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

// main resource 服务代码生成工具入口
func main() {
	if len(os.Args) < 3 {
		log.Fatal("Usage: tools <command> <args...>\nCommands:\n  convertor <bizName> [-ent <entName>] [-co <fieldMappings>] - Generate convertor code\n  fieldMappings format: srcField:dstField,srcField2:dstField2")
	}

	command := os.Args[1]

	switch command {
	case "convertor":
		bizName := os.Args[2]
		entName := ""                          // 为空时按 DO 文件名自动推断 Ent 结构。
		coFieldMappings := map[string]string{} // 为空时使用默认字段匹配规则。

		for i := 3; i < len(os.Args); i++ {
			if os.Args[i] == "-ent" && i+1 < len(os.Args) {
				entName = os.Args[i+1]
				i++
			} else if os.Args[i] == "-co" && i+1 < len(os.Args) {
				for pair := range strings.SplitSeq(os.Args[i+1], ",") {
					parts := strings.Split(pair, ":")
					if len(parts) == 2 {
						coFieldMappings[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
					}
				}
				i++
			}
		}

		GenerateConvertor(bizName, entName, coFieldMappings)
		fmt.Println("Convertor generated successfully for:", bizName)
	default:
		log.Fatalf("Unknown command: %s", command)
	}
}
