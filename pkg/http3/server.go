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

package http3

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"sync"

	quicHTTP3 "github.com/quic-go/quic-go/http3"

	"github.com/leyramu/lersosa/pkg/log"
)

// Config 定义 HTTP/3 服务配置。
type Config struct {
	Enable   bool
	Addr     string
	CertFile string
	KeyFile  string
}

// Server 是 QUIC/HTTP3 的 Kratos transport.Server 实现。
// UDP 提供完整 HTTP/3 服务；TCP 仅用于 Alt-Svc 广播供客户端发现 QUIC 端点。
type Server struct {
	cfg     Config
	server  *quicHTTP3.Server
	tcpSrv  *http.Server
	log     *log.Helper
	enabled bool
}

// NewServer 创建 HTTP/3 Server。
func NewServer(cfg Config, handler http.Handler, logger log.Logger) *Server {
	logVal := log.NewHelper(logger)
	if !cfg.Enable {
		return &Server{
			cfg:     cfg,
			log:     logVal,
			enabled: false,
		}
	}
	if cfg.Addr == "" {
		cfg.Addr = ":443"
	}

	quicSrv := &quicHTTP3.Server{
		Addr:    cfg.Addr,
		Handler: handler,
	}

	// TCP：转发业务请求 + 注入 Alt-Svc 头供客户端发现 QUIC
	tcpHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = quicSrv.SetQUICHeaders(w.Header())
		handler.ServeHTTP(w, r)
	})

	tcpSrv := &http.Server{
		Handler: tcpHandler,
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS13,
			NextProtos: []string{"h2", "http/1.1"},
		},
	}

	return &Server{
		cfg:     cfg,
		server:  quicSrv,
		tcpSrv:  tcpSrv,
		log:     logVal,
		enabled: true,
	}
}

// Start 启动 HTTP/3 服务。
// UDP：完整 QUIC/HTTP3 服务
// TCP：仅 Alt-Svc 广播 + 426 拒绝
func (s *Server) Start(ctx context.Context) error {
	if !s.enabled {
		s.log.Debug("http3 server disabled")
		return nil
	}
	if s.cfg.CertFile == "" || s.cfg.KeyFile == "" {
		return errors.New("http3 tls cert_file and key_file are required")
	}

	ln, err := net.Listen("tcp", s.cfg.Addr)
	if err != nil {
		return err
	}

	s.log.Infof("[HTTP3] QUIC (UDP) + Alt-Svc (TCP) listening on: %s", s.cfg.Addr)

	var wg sync.WaitGroup

	// TCP：仅 Alt-Svc 广播
	wg.Go(func() {
		if err := s.tcpSrv.ServeTLS(ln, s.cfg.CertFile, s.cfg.KeyFile); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.log.Errorf("[HTTP3] TCP Alt-Svc server error: %v", err)
		}
	})

	// UDP：完整 QUIC/HTTP3
	wg.Go(func() {
		if err := s.server.ListenAndServeTLS(s.cfg.CertFile, s.cfg.KeyFile); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.log.Errorf("[HTTP3] QUIC server error: %v", err)
		}
	})

	wg.Wait()
	return nil
}

// Stop 优雅停止 HTTP/3 服务。
func (s *Server) Stop(ctx context.Context) error {
	if !s.enabled {
		return nil
	}
	s.log.Info("[HTTP3] server stopping")

	var firstErr error
	if s.tcpSrv != nil {
		if err := s.tcpSrv.Shutdown(ctx); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if s.server != nil {
		if err := s.server.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}
