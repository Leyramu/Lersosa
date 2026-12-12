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

package log

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	colorReset      = "\033[0m"
	colorBold       = "\033[1m"
	colorDim        = "\033[2m"
	colorRed        = "\033[31m"
	colorGreen      = "\033[32m"
	colorYellow     = "\033[33m"
	colorBlue       = "\033[34m"
	colorPurple     = "\033[35m"
	colorCyan       = "\033[36m"
	colorBrightRed  = "\033[91m"
	colorBrightBlue = "\033[94m"
)

const LevelFatal = slog.Level(12)

var levelColors = map[slog.Level]string{
	slog.LevelDebug: colorPurple,
	slog.LevelInfo:  colorGreen,
	slog.LevelWarn:  colorYellow,
	slog.LevelError: colorBrightRed,
	LevelFatal:      colorRed + colorBold,
}

var levelLabels = map[slog.Level]string{
	slog.LevelDebug: "DEBUG",
	slog.LevelInfo:  "INFO",
	slog.LevelWarn:  "WARN",
	slog.LevelError: "ERROR",
	LevelFatal:      "FATAL",
}

// Config 日志配置
type Config struct {
	// Colorful 控制 ANSI 彩色输出。
	Colorful bool
	// AutoColor 根据输出终端与 NO_COLOR 自动决定是否使用颜色。
	AutoColor bool
	// Caller 控制调用位置输出。
	Caller bool
	// TimeFormat 定义本地时间格式。
	TimeFormat string
	// Output 是日志输出目标。
	Output io.Writer
	// ShowModule 控制业务模块输出。
	ShowModule bool
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		AutoColor:  true,
		Caller:     true,
		TimeFormat: "2006-01-02 15:04:05.000",
		Output:     os.Stdout,
		ShowModule: true,
	}
}

// Logger 是 Kratos v3 使用的标准 slog 日志类型。
type Logger = *slog.Logger

// prettyHandler 保留项目原有的文本格式，同时实现 slog.Handler。
type prettyHandler struct {
	config *Config
	pool   *sync.Pool
	mu     *sync.Mutex
	attrs  []slog.Attr
	groups []string
}

// NewLogger 创建新的日志记录器
func NewLogger(opts ...Option) Logger {
	cfg := DefaultConfig()
	for _, opt := range opts {
		opt(cfg)
	}
	if cfg.AutoColor {
		cfg.Colorful = supportsColor(cfg.Output)
	}

	handler := &prettyHandler{
		config: cfg,
		pool: &sync.Pool{
			New: func() any {
				return new(bytes.Buffer)
			},
		},
		mu: new(sync.Mutex),
	}
	return slog.New(handler)
}

// Option 配置选项
type Option func(*Config)

// WithColorful 设置是否启用彩色输出
func WithColorful(colorful bool) Option {
	return func(c *Config) {
		c.Colorful = colorful
		c.AutoColor = false
	}
}

// WithAutoColor 设置是否根据输出环境自动启用颜色。
func WithAutoColor(auto bool) Option {
	return func(c *Config) {
		c.AutoColor = auto
	}
}

// WithCaller 设置是否显示调用者信息
func WithCaller(caller bool) Option {
	return func(c *Config) {
		c.Caller = caller
	}
}

// WithOutput 设置输出目标
func WithOutput(output io.Writer) Option {
	return func(c *Config) {
		c.Output = output
	}
}

// WithShowModule 设置是否显示模块信息
func WithShowModule(show bool) Option {
	return func(c *Config) {
		c.ShowModule = show
	}
}

func (l *prettyHandler) Enabled(_ context.Context, _ slog.Level) bool { return true }

func (l *prettyHandler) Handle(_ context.Context, record slog.Record) error {
	buf, ok := l.pool.Get().(*bytes.Buffer)
	if !ok {
		buf = new(bytes.Buffer)
	}
	buf.Reset()
	defer l.pool.Put(buf)

	fields := make(map[string]any, record.NumAttrs()+len(l.attrs))
	var module, message, callerInfo, serviceName string
	message = record.Message

	consume := func(attr slog.Attr) {
		attr.Value = attr.Value.Resolve()
		key := attr.Key
		value := attr.Value.Any()
		switch key {
		case "module":
			module = fmt.Sprint(value)
		case "caller":
			callerInfo = fmt.Sprint(value)
		case "service.name":
			serviceName = fmt.Sprint(value)
		case "ts":
			// 时间由 formatter 统一生成，避免各服务格式不一致。
		default:
			if !isEmptyValue(value) {
				fields[key] = value
			}
		}
	}
	for _, attr := range l.attrs {
		consume(attr)
	}
	record.Attrs(func(attr slog.Attr) bool {
		consume(attr)
		return true
	})
	if l.config.ShowModule && module == "" || l.config.Caller && (callerInfo == "" || callerInfo == "<nil>") {
		location := callerLocation(record.PC)
		if module == "" {
			module = location.module
		}
		if callerInfo == "" || callerInfo == "<nil>" {
			callerInfo = location.caller
		}
	}

	writeStyled(buf, time.Now().Format(l.config.TimeFormat), colorDim, l.config.Colorful)
	buf.WriteByte(' ')

	level := record.Level
	levelLabel, ok := levelLabels[level]
	if !ok {
		levelLabel = strings.ToUpper(level.String())
	}
	writeStyled(buf, fmt.Sprintf("%-5s", levelLabel), levelColors[level], l.config.Colorful)
	buf.WriteByte(' ')

	if serviceName != "" {
		writeBracketed(buf, serviceName, colorBrightBlue, l.config.Colorful)
		buf.WriteByte(' ')
	}
	if l.config.ShowModule && module != "" {
		writeBracketed(buf, module, colorCyan, l.config.Colorful)
		buf.WriteByte(' ')
	}

	if l.config.Caller {
		if callerInfo != "" {
			writeStyled(buf, normalizeCaller(callerInfo), colorDim, l.config.Colorful)
			buf.WriteString(" - ")
		}
	}

	if message != "" {
		if level >= slog.LevelError {
			writeStyled(buf, message, levelColors[level], l.config.Colorful)
		} else {
			buf.WriteString(message)
		}
	}

	writeFields(buf, fields, l.config.Colorful)
	buf.WriteByte('\n')

	l.mu.Lock()
	defer l.mu.Unlock()
	_, err := l.config.Output.Write(buf.Bytes())
	return err
}

func (l *prettyHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	clone := *l
	clone.attrs = append(slices.Clone(l.attrs), attrs...)
	return &clone
}

func (l *prettyHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return l
	}
	clone := *l
	clone.groups = append(slices.Clone(l.groups), name)
	return &clone
}

func supportsColor(output io.Writer) bool {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	file, ok := output.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func writeStyled(buf *bytes.Buffer, value, color string, colorful bool) {
	if colorful && color != "" {
		buf.WriteString(color)
		buf.WriteString(value)
		buf.WriteString(colorReset)
		return
	}
	buf.WriteString(value)
}

func writeBracketed(buf *bytes.Buffer, value, color string, colorful bool) {
	writeStyled(buf, "["+value+"]", color, colorful)
}

func writeFields(buf *bytes.Buffer, fields map[string]any, colorful bool) {
	if len(fields) == 0 {
		return
	}
	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		buf.WriteByte(' ')
		writeStyled(buf, key, colorBlue, colorful)
		buf.WriteByte('=')
		buf.WriteString(formatValue(fields[key]))
	}
}

func formatValue(value any) string {
	text := fmt.Sprint(value)
	if strings.ContainsAny(text, " \t\r\n") {
		return fmt.Sprintf("%q", text)
	}
	return text
}

func isEmptyValue(value any) bool {
	if value == nil {
		return true
	}
	switch typed := value.(type) {
	case string:
		return typed == ""
	default:
		return false
	}
}

type logLocation struct{ module, caller string }

var moduleCallers sync.Map

func callerLocation(recordPC uintptr) logLocation {
	callers := make([]uintptr, 24)
	count := runtime.Callers(3, callers)
	frames := runtime.CallersFrames(callers[:count])
	for {
		frame, more := frames.Next()
		file := filepath.ToSlash(frame.File)
		if (strings.Contains(file, "/app/") || strings.Contains(file, "/pkg/")) &&
			(!strings.Contains(file, "/pkg/log/") || strings.HasSuffix(file, "_test.go")) {
			module, ok := moduleCallers.Load(frame.PC)
			if !ok {
				module, _ = moduleCallers.LoadOrStore(frame.PC, moduleFromFrame(frame))
			}
			name, ok := module.(string)
			if !ok {
				name = moduleFromFrame(frame)
			}
			return logLocation{module: name, caller: fmt.Sprintf("%s:%d", trimProjectPath(file), frame.Line)}
		}
		if !more {
			break
		}
	}
	frame, _ := runtime.CallersFrames([]uintptr{recordPC}).Next()
	return logLocation{module: moduleFromFrame(frame), caller: fmt.Sprintf("%s:%d", trimProjectPath(frame.File), frame.Line)}
}

func moduleFromFrame(frame runtime.Frame) string {
	module := extractModulePath(frame.File)
	// Go records receiver types in method symbols; both pointer and value
	// receivers can be identified without domain-specific names or mappings.
	function := frame.Function[strings.LastIndex(frame.Function, "/")+1:]
	parts := strings.Split(function, ".")
	if len(parts) >= 3 {
		receiver := strings.Trim(parts[1], "(*)")
		if receiver != "" && !strings.HasPrefix(receiver, "func") {
			module += "/" + receiver
		}
	}
	return module
}

func normalizeCaller(caller string) string {
	return trimProjectPath(filepath.ToSlash(caller))
}

func trimProjectPath(path string) string {
	for _, marker := range []string{"/app/", "/pkg/"} {
		if index := strings.Index(path, marker); index >= 0 {
			return path[index+1:]
		}
	}
	return path
}

// Helper 日志助手（兼容 Kratos）
type Helper struct {
	logger Logger
	ctx    context.Context
}

// NewHelper 创建日志助手
func NewHelper(logger Logger) *Helper {
	if logger == nil {
		logger = slog.Default()
	}
	return &Helper{logger: logger, ctx: context.Background()}
}

// Debug 调试日志
func (h *Helper) Debug(a ...any) {
	h.logger.DebugContext(h.ctx, fmt.Sprint(a...))
}

// Debugf 格式化调试日志
func (h *Helper) Debugf(format string, a ...any) {
	h.logger.DebugContext(h.ctx, fmt.Sprintf(format, a...))
}

// Info 信息日志
func (h *Helper) Info(a ...any) {
	h.logger.InfoContext(h.ctx, fmt.Sprint(a...))
}

// Infof 格式化信息日志
func (h *Helper) Infof(format string, a ...any) {
	h.logger.InfoContext(h.ctx, fmt.Sprintf(format, a...))
}

// Warn 警告日志
func (h *Helper) Warn(a ...any) {
	h.logger.WarnContext(h.ctx, fmt.Sprint(a...))
}

// Warnf 格式化警告日志
func (h *Helper) Warnf(format string, a ...any) {
	h.logger.WarnContext(h.ctx, fmt.Sprintf(format, a...))
}

// Error 错误日志
func (h *Helper) Error(a ...any) {
	h.logger.ErrorContext(h.ctx, fmt.Sprint(a...))
}

// Errorf 格式化错误日志
func (h *Helper) Errorf(format string, a ...any) {
	h.logger.ErrorContext(h.ctx, fmt.Sprintf(format, a...))
}

// Fatal 致命错误日志
func (h *Helper) Fatal(a ...any) {
	h.logger.Log(h.ctx, LevelFatal, fmt.Sprint(a...))
	os.Exit(1)
}

// Fatalf 格式化致命错误日志
func (h *Helper) Fatalf(format string, a ...any) {
	h.logger.Log(h.ctx, LevelFatal, fmt.Sprintf(format, a...))
	os.Exit(1)
}

// WithContext 让日志记录使用调用链上下文。
func (h *Helper) WithContext(ctx context.Context) *Helper {
	if ctx == nil {
		ctx = context.Background()
	}
	return &Helper{logger: h.logger, ctx: ctx}
}

// NewHelperWithAutoModule is retained for source compatibility.
// Deprecated: NewHelper uses the actual log caller for automatic modules.
func NewHelperWithAutoModule(logger Logger, _ ...int) *Helper {
	return NewHelper(logger)
}

// With 返回携带结构化字段的新 slog.Logger。
func With(logger Logger, keyvals ...any) Logger {
	if logger == nil {
		logger = slog.Default()
	}
	return logger.With(keyvals...)
}

// NewStdLogger 提供旧调用点需要的 writer 日志构造器，但底层是 slog。
func NewStdLogger(writer io.Writer) Logger {
	return NewLogger(WithOutput(writer), WithColorful(false), WithCaller(false))
}

// DefaultLogger 供只需要默认 logger 的构造器调用。
var DefaultLogger = slog.Default()

// ModulePath 根据调用位置自动提取模块路径
func ModulePath(skip ...int) string {
	skipLevel := 2
	if len(skip) > 0 {
		skipLevel = skip[0]
	}

	_, file, _, ok := runtime.Caller(skipLevel)
	if !ok {
		return "unknown"
	}

	return extractModulePath(file)
}

// extractModulePath 从完整文件路径提取模块标识
func extractModulePath(filePath string) string {
	filePath = filepath.ToSlash(filePath)

	const appMarker = "/app/"
	appIdx := strings.Index(filePath, appMarker)
	if appIdx == -1 {
		// 尝试 /pkg/ 标记
		pkgMarker := "/pkg/"
		if pkgIdx := strings.Index(filePath, pkgMarker); pkgIdx != -1 {
			remaining := filePath[pkgIdx+len(pkgMarker):]
			dirPath := filepath.ToSlash(filepath.Dir(remaining))
			return "pkg/" + dirPath
		}
		return "unknown"
	}

	remaining := filePath[appIdx+len(appMarker):]
	dirPath := filepath.ToSlash(filepath.Dir(remaining))

	parts := strings.Split(dirPath, "/")
	if len(parts) < 2 {
		return strings.Join(parts, "/")
	}

	serviceName := parts[0] + "-" + parts[1]

	var moduleParts []string
	for i := 2; i < len(parts); i++ {
		if parts[i] != "" && parts[i] != "internal" {
			moduleParts = append(moduleParts, parts[i])
		}
	}

	if len(moduleParts) == 0 {
		return serviceName
	}

	return serviceName + "/" + strings.Join(moduleParts, "/")
}
