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

package strutil

import "strings"

var menuIconAliases = map[string]string{
	"system":             "AppstoreOutlined",
	"monitor":            "MonitorOutlined",
	"tool":               "ToolOutlined",
	"chart":              "BankOutlined",
	"list":               "BankOutlined",
	"form":               "InboxOutlined",
	"peoples":            "SafetyCertificateOutlined",
	"user":               "TeamOutlined",
	"users":              "TeamOutlined",
	"team":               "TeamOutlined",
	"tree-table":         "DotChartOutlined",
	"tree":               "BankOutlined",
	"post":               "FileTextOutlined",
	"dict":               "DatabaseOutlined",
	"edit":               "SettingOutlined",
	"message":            "MessageOutlined",
	"international":      "RobotOutlined",
	"log":                "FileSearchOutlined",
	"online":             "LoginOutlined",
	"redis":              "HddOutlined",
	"cache":              "HddOutlined",
	"job":                "ScheduleOutlined",
	"nacos":              "CloudServerOutlined",
	"server":             "CloudServerOutlined",
	"logininfor":         "LoginOutlined",
	"code":               "CodeOutlined",
	"guide":              "BranchesOutlined",
	"star":               "StarOutlined",
	"upload":             "UploadOutlined",
	"category":           "ApartmentOutlined",
	"workflow":           "ApiOutlined",
	"my-task":            "CheckCircleOutlined",
	"waiting":            "ScheduleOutlined",
	"finish":             "CheckCircleOutlined",
	"my-copy":            "ProfileOutlined",
	"process-definition": "DeploymentUnitOutlined",
	"process-instance":   "ClusterOutlined",
	"input":              "KeyOutlined",
	"link":               "LinkOutlined",
	"bug":                "BugOutlined",
	"component":          "AppstoreOutlined",
	"nested":             "BranchesOutlined",
	"swagger":            "ReadOutlined",
	"build":              "ControlOutlined",
	"druid":              "DatabaseOutlined",
	"sync":               "SyncOutlined",
	"branches":           "BranchesOutlined",
	"node":               "NodeIndexOutlined",
	"play":               "PlayCircleOutlined",
	"schedule":           "ScheduleOutlined",
	"leave":              "FormOutlined",
	"#":                  "AppstoreOutlined",
	"":                   "AppstoreOutlined",
}

// NormalizeMenuIcon 将菜单图标归一化为 Ant Design 组件名
func NormalizeMenuIcon(icon string) string {
	text := strings.TrimSpace(icon)
	if strings.HasSuffix(text, "Outlined") {
		return text
	}
	if mapped, ok := menuIconAliases[strings.ToLower(text)]; ok {
		return mapped
	}
	return "AppstoreOutlined"
}
