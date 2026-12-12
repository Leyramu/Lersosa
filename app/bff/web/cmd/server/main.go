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
	"context"
	"flag"
	"os"

	"github.com/go-kratos/kratos/v3"
	"github.com/go-kratos/kratos/v3/config"
	configenv "github.com/go-kratos/kratos/v3/config/env"
	"github.com/go-kratos/kratos/v3/config/file"
	kratosHTTP "github.com/go-kratos/kratos/v3/transport/http"

	"github.com/leyramu/lersosa/app/bff/web/internal/conf"
	pkgLog "github.com/leyramu/lersosa/pkg/log"
	"github.com/leyramu/lersosa/pkg/observability"

	_ "go.uber.org/automaxprocs"
)

var (
	// Name 是编译产物名称。
	Name = "bff-web"
	// Version 是编译版本。
	Version  = "dev"
	flagconf string
	id, _    = os.Hostname()
)

func init() {
	flag.StringVar(&flagconf, "conf", "../../configs", "config path, eg: -conf config.yaml")
}

func newApp(
	logger pkgLog.Logger,
	hs *kratosHTTP.Server,
) *kratos.App {
	return kratos.New(
		kratos.ID(id),
		kratos.Name(Name),
		kratos.Version(Version),
		kratos.Metadata(map[string]string{}),
		kratos.Logger(logger),
		kratos.Server(
			hs,
		),
	)
}

func main() {
	flag.Parse()
	shutdownTelemetry, err := observability.Setup(context.Background(), Name, Version)
	if err != nil {
		panic(err)
	}
	defer observability.Shutdown(shutdownTelemetry)
	logger := pkgLog.NewServiceLogger(
		id,
		Name,
		Version,
	)

	cfg := config.New(
		config.WithSource(
			file.NewSource(flagconf),
			configenv.NewSource("LERSOSA_"),
		),
	)
	defer func(cfg config.Config) {
		err := cfg.Close()
		if err != nil {
			panic(err)
		}
	}(cfg)

	if err := cfg.Load(); err != nil {
		panic(err)
	}

	var bootstrap conf.Bootstrap
	if err := cfg.Scan(&bootstrap); err != nil {
		panic(err)
	}

	app, cleanup, err := wireApp(bootstrap.Server, bootstrap.Client, bootstrap.Data, logger)
	if err != nil {
		panic(err)
	}
	defer cleanup()

	if err := app.Run(); err != nil {
		panic(err)
	}
}
