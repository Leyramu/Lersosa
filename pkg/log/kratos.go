package log

import (
	"log/slog"
	"os"
	"strings"
)

// NewKratosLogger 创建与 Kratos 集成的日志记录器
func NewKratosLogger() *slog.Logger {
	switch colorMode() {
	case "always":
		return NewDevelopmentLogger()
	case "never":
		return NewProductionLogger()
	default:
		return NewLogger(
			WithAutoColor(true),
			WithCaller(true),
			WithShowModule(true),
			WithOutput(os.Stdout),
		)
	}
}

// NewServiceLogger 创建携带服务与链路字段的 Kratos 日志记录器。
func NewServiceLogger(
	serviceID string,
	serviceName string,
	serviceVersion string,
	traceValues ...any,
) *slog.Logger {
	logger := With(
		NewKratosLogger(),
		"service.id", serviceID,
		"service.name", serviceName,
		"service.version", serviceVersion,
	)
	if len(traceValues) >= 2 {
		logger = With(logger, "trace.id", traceValues[0], "span.id", traceValues[1])
	}
	return logger
}

// NewProductionLogger 创建适合日志采集器处理的无 ANSI 文本日志。
func NewProductionLogger() *slog.Logger {
	return NewLogger(
		WithColorful(false), // 禁用彩色（便于日志收集）
		WithCaller(true),
		WithShowModule(true),
		WithOutput(os.Stdout),
	)
}

// NewDevelopmentLogger 开发环境日志配置（完整信息）
func NewDevelopmentLogger() *slog.Logger {
	return NewLogger(
		WithColorful(true),
		WithCaller(true),
		WithShowModule(true),
		WithOutput(os.Stdout),
	)
}

func colorMode() string {
	if os.Getenv("NO_COLOR") != "" {
		return "never"
	}

	switch strings.ToLower(strings.TrimSpace(os.Getenv("LOG_COLOR"))) {
	case "always", "true", "1", "on":
		return "always"
	case "never", "false", "0", "off":
		return "never"
	case "auto":
		return "auto"
	}

	environment := firstEnvironment("LERSOSA_ENV", "APP_ENV", "ENV")
	switch strings.ToLower(strings.TrimSpace(environment)) {
	case "prod", "production":
		return "never"
	default:
		// 本地 IDE 通常会重定向 stdout，开发环境默认强制保留 ANSI 颜色。
		return "always"
	}
}

func firstEnvironment(keys ...string) string {
	for _, key := range keys {
		if value := os.Getenv(key); value != "" {
			return value
		}
	}
	return ""
}
