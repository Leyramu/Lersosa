package db

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
)

// SourceInfo 描述数据库连接 source 中可复用的结构化信息。
type SourceInfo struct {
	Driver   string
	Host     string
	Port     int64
	User     string
	Password string
	Database string
	Schema   string
	Options  map[string]string
}

// ParseSource 解析常见 URL DSN 和 lib/pq keyword DSN。
func ParseSource(driver, source string) (SourceInfo, error) {
	driver = NormalizeDriver(driver)
	source = strings.TrimSpace(source)
	if driver == "" {
		return SourceInfo{}, fmt.Errorf("db driver is empty")
	}
	if source == "" {
		return SourceInfo{}, fmt.Errorf("db source is empty")
	}
	if strings.Contains(source, "://") {
		return parseURLSource(driver, source)
	}
	return parseKeywordSource(driver, source)
}

// NormalizeDriver 归一化数据库驱动名称。
func NormalizeDriver(driver string) string {
	switch strings.ToLower(strings.TrimSpace(driver)) {
	case "postgresql", "pgx":
		return "postgres"
	default:
		return strings.ToLower(strings.TrimSpace(driver))
	}
}

func parseURLSource(driver, source string) (SourceInfo, error) {
	parsed, err := url.Parse(source)
	if err != nil {
		return SourceInfo{}, err
	}
	info := SourceInfo{
		Driver:  driver,
		Host:    parsed.Hostname(),
		Options: queryOptions(parsed.Query()),
	}
	if parsed.Scheme != "" {
		info.Driver = NormalizeDriver(parsed.Scheme)
	}
	if port := parsed.Port(); port != "" {
		value, err := strconv.ParseInt(port, 10, 64)
		if err != nil {
			return SourceInfo{}, fmt.Errorf("invalid db port: %w", err)
		}
		info.Port = value
	}
	info.User = parsed.User.Username()
	info.Password, _ = parsed.User.Password()
	info.Database = strings.TrimPrefix(parsed.Path, "/")
	info.Schema = firstNonEmptyOption(info.Options, "search_path", "schema")
	return fillSourceDefaults(info), nil
}

func parseKeywordSource(driver, source string) (SourceInfo, error) {
	options := parseKeywordOptions(source)
	info := SourceInfo{
		Driver:   driver,
		Host:     options["host"],
		User:     options["user"],
		Password: options["password"],
		Database: firstNonEmptyOption(options, "dbname", "db", "database"),
		Schema:   firstNonEmptyOption(options, "search_path", "schema"),
		Options:  options,
	}
	if port := options["port"]; port != "" {
		value, err := strconv.ParseInt(port, 10, 64)
		if err != nil {
			return SourceInfo{}, fmt.Errorf("invalid db port: %w", err)
		}
		info.Port = value
	}
	return fillSourceDefaults(info), nil
}

func parseKeywordOptions(source string) map[string]string {
	values := make(map[string]string)
	for item := range strings.FieldsSeq(source) {
		key, value, ok := strings.Cut(item, "=")
		if !ok {
			continue
		}
		values[strings.ToLower(strings.TrimSpace(key))] = trimDSNValue(value)
	}
	return values
}

func queryOptions(query url.Values) map[string]string {
	values := make(map[string]string, len(query))
	for key := range query {
		values[strings.ToLower(key)] = trimDSNValue(query.Get(key))
	}
	return values
}

func fillSourceDefaults(info SourceInfo) SourceInfo {
	if host, port, err := net.SplitHostPort(info.Host); err == nil {
		info.Host = host
		if info.Port == 0 {
			if value, parseErr := strconv.ParseInt(port, 10, 64); parseErr == nil {
				info.Port = value
			}
		}
	}
	if info.Port == 0 {
		switch info.Driver {
		case "postgres":
			info.Port = 5432
		case "mysql":
			info.Port = 3306
		}
	}
	if info.Host == "" {
		info.Host = "127.0.0.1"
	}
	return info
}

func firstNonEmptyOption(values map[string]string, keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(values[strings.ToLower(key)]); value != "" {
			return value
		}
	}
	return ""
}
