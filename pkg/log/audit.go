package log

import (
	"context"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	kratoshttp "github.com/go-kratos/kratos/v3/transport/http"

	graphqltransport "github.com/leyramu/lersosa/pkg/graphql"
)

// AuditRecord 是采集的操作信息，由调用方写入具体日志服务。
type AuditRecord struct {
	TenantID      int64
	Title         string
	BusinessType  string
	Method        string
	RequestMethod string
	OperatorType  string
	OperName      string
	OperURL       string
	OperIP        string
	Status        string
	ErrorMsg      string
	CostTime      int64
}

type AuditWriter interface {
	Write(context.Context, *AuditRecord) error
}

// AuditWriterFunc 将调用方的日志写入回调接入日志采集。
type AuditWriterFunc func(context.Context, *AuditRecord) error

func (writer AuditWriterFunc) Write(ctx context.Context, record *AuditRecord) error {
	return writer(ctx, record)
}

// AuditActorResolver 从调用方上下文读取操作者信息；日志框架不负责认证。
type AuditActorResolver func(context.Context) (userID, tenantID int64, username string, authenticated bool)

const (
	auditQueueCapacity = 256
	auditWriteTimeout  = 5 * time.Second
)

type auditEntry struct {
	ctx    context.Context
	record AuditRecord
}

type AuditLogger struct {
	writer AuditWriter
	actor  AuditActorResolver
	helper *Helper
	queue  chan auditEntry
	done   chan struct{}
	mu     sync.RWMutex
	closed bool
}

func NewAuditLogger(writer AuditWriter, actor AuditActorResolver, logger Logger) *AuditLogger {
	collector := &AuditLogger{
		writer: writer, actor: actor, helper: NewHelper(logger),
		queue: make(chan auditEntry, auditQueueCapacity), done: make(chan struct{}),
	}
	go collector.run()
	return collector
}

func AuditHTTPFilter(auditLogger *AuditLogger) kratoshttp.FilterFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			if graphqltransport.IsGraphQLPath(request.URL.Path) {
				ctx := graphqltransport.WithMutationObserver(request.Context(), auditLogger.LogGraphQLMutation)
				ctx = graphqltransport.WithRequest(ctx, request)
				next.ServeHTTP(response, request.WithContext(ctx))
				return
			}
			_, tenantID, username, authenticated := auditLogger.actor(request.Context())
			if !authenticated || !isAuditedMutation(request.Method, request.URL.Path) {
				next.ServeHTTP(response, request)
				return
			}

			startedAt := time.Now()
			recorder := &statusRecorder{ResponseWriter: response, status: http.StatusOK}
			next.ServeHTTP(recorder, request)

			status := "success"
			errorMessage := ""
			if recorder.status >= http.StatusBadRequest {
				status = "fail"
				errorMessage = http.StatusText(recorder.status)
			}
			record := &AuditRecord{
				TenantID:      tenantID,
				Title:         resourceTitle(request.URL.Path),
				BusinessType:  businessType(request.URL.Path),
				Method:        request.URL.Path,
				RequestMethod: request.Method,
				OperatorType:  "manage",
				OperName:      username,
				OperURL:       request.URL.Path,
				OperIP:        requestIP(request),
				Status:        status,
				ErrorMsg:      errorMessage,
				CostTime:      time.Since(startedAt).Milliseconds(),
			}
			auditLogger.append(request.Context(), record)
		})
	}
}

// LogGraphQLMutation 依据实际字段执行结果逐项审计 GraphQL Mutation。
func (auditLogger *AuditLogger) LogGraphQLMutation(event graphqltransport.MutationEvent) {
	if event.Request == nil {
		return
	}
	userID, tenantID, username, authenticated := auditLogger.actor(event.Request.Context())
	if !authenticated || userID <= 0 {
		return
	}
	status, errorMessage := "success", ""
	if event.Err != nil {
		status, errorMessage = "fail", event.Err.Error()
	}
	record := &AuditRecord{
		TenantID:      tenantID,
		Title:         event.Field,
		BusinessType:  businessType("/" + event.Field),
		Method:        event.Field,
		RequestMethod: http.MethodPost,
		OperatorType:  "manage",
		OperName:      username,
		OperURL:       event.Request.URL.Path,
		OperIP:        requestIP(event.Request),
		Status:        status,
		ErrorMsg:      errorMessage,
	}
	auditLogger.append(event.Request.Context(), record)
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (recorder *statusRecorder) WriteHeader(status int) {
	recorder.status = status
	recorder.ResponseWriter.WriteHeader(status)
}

func (recorder *statusRecorder) Unwrap() http.ResponseWriter {
	return recorder.ResponseWriter
}

func (recorder *statusRecorder) Flush() {
	if flusher, ok := recorder.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func isAuditedMutation(method, path string) bool {
	if graphqltransport.IsGraphQLPath(path) {
		return false
	}
	if method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions {
		return false
	}
	lowerPath := strings.ToLower(path)
	if strings.Contains(lowerPath, "/operlog/") || strings.Contains(lowerPath, "/logininfor/") {
		return false
	}
	for _, suffix := range []string{"/page", "/get", "/list", "/tree", "/metadata"} {
		if strings.HasSuffix(lowerPath, suffix) {
			return false
		}
	}
	return true
}

func businessType(path string) string {
	lowerPath := strings.ToLower(path)
	switch {
	case strings.Contains(lowerPath, "assign"), strings.Contains(lowerPath, "auth"):
		return "auth"
	case strings.Contains(lowerPath, "remove"), strings.Contains(lowerPath, "delete"):
		return "delete"
	case strings.Contains(lowerPath, "save"), strings.Contains(lowerPath, "create"):
		return "insert"
	case strings.Contains(lowerPath, "clean"):
		return "cleardata"
	case strings.Contains(lowerPath, "export"):
		return "export"
	default:
		return "update"
	}
}

func resourceTitle(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) >= 3 {
		return parts[len(parts)-2]
	}
	return path
}

func requestIP(request *http.Request) string {
	if forwarded := strings.TrimSpace(strings.Split(request.Header.Get("X-Forwarded-For"), ",")[0]); forwarded != "" {
		return forwarded
	}
	host, _, err := net.SplitHostPort(request.RemoteAddr)
	if err == nil {
		return host
	}
	return request.RemoteAddr
}

// Close 停止接收并等待所有已入队日志写入完成；由服务关闭后的清理函数调用。
func (auditLogger *AuditLogger) Close() {
	auditLogger.mu.Lock()
	if !auditLogger.closed {
		auditLogger.closed = true
		close(auditLogger.queue)
	}
	auditLogger.mu.Unlock()
	<-auditLogger.done
}

func (auditLogger *AuditLogger) append(ctx context.Context, record *AuditRecord) {
	auditLogger.mu.RLock()
	defer auditLogger.mu.RUnlock()
	if auditLogger.closed {
		auditLogger.helper.Warn("operation log collector is closed")
		return
	}
	// 队列满时等待后台消费，不静默丢弃；复制记录并保留下游调用所需的上下文值。
	auditLogger.queue <- auditEntry{ctx: context.WithoutCancel(ctx), record: *record}
}

func (auditLogger *AuditLogger) run() {
	defer close(auditLogger.done)
	for entry := range auditLogger.queue {
		ctx, cancel := context.WithTimeout(entry.ctx, auditWriteTimeout)
		err := auditLogger.writer.Write(ctx, &entry.record)
		cancel()
		if err != nil {
			auditLogger.helper.Warnf("write operation audit log failed: %v", err)
		}
	}
}
