package elasticsearch

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/elastic/elastic-transport-go/v8/elastictransport"
	"github.com/elastic/go-elasticsearch/v9"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

// EsClient ElasticSearch 客户端封装.
type EsClient struct {
	client *elasticsearch.Client
	once   sync.Once
	err    error
}

// InitEsClient 初始化全局 ElasticSearch 客户端.
func (e *EsClient) InitEsClient(addr []string, username, password, cloudID, apiKey, certFile, keyFile, caFile string) error {
	e.once.Do(func() {
		var opts []elasticsearch.Option

		// 配置地址或 CloudID
		if cloudID != "" {
			opts = append(opts, elasticsearch.WithCloudID(cloudID))
		} else if len(addr) > 0 {
			opts = append(opts, elasticsearch.WithAddresses(addr...))
		}

		// 配置认证信息
		if apiKey != "" {
			opts = append(opts, elasticsearch.WithAPIKey(apiKey))
		} else if username != "" && password != "" {
			opts = append(opts, elasticsearch.WithBasicAuth(username, password))
		}

		// 包装 OpenTelemetry 传输层
		opts = append(opts, elasticsearch.WithTransportOptions(
			elastictransport.WithTransport(otelhttp.NewTransport(http.DefaultTransport)),
		))

		// 创建客户端
		var err error
		e.client, err = elasticsearch.New(opts...)
		if err != nil {
			e.err = err
			return
		}

		// 执行健康检查
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		done := make(chan error, 1)
		go func() {
			res, err := e.client.Ping()
			if res != nil {
				_ = res.Body.Close()
			}
			done <- err
		}()

		select {
		case pingErr := <-done:
			if pingErr != nil {
				e.err = pingErr
			}
		case <-ctx.Done():
			e.err = ctx.Err()
		}
	})

	return e.err
}

// GetEsClient 获取全局 ElasticSearch 客户端.
func (e *EsClient) GetEsClient() *elasticsearch.Client {
	if e.client == nil {
		panic("ElasticSearch 客户端初始化失败")
	}
	return e.client
}

var esClientSingleton = &EsClient{}

// InitEsClient 初始化 ElasticSearch 客户端.
func InitEsClient(addr []string, username, password, cloudID, apiKey, certFile, keyFile, caFile string) error {
	return esClientSingleton.InitEsClient(addr, username, password, cloudID, apiKey, certFile, keyFile, caFile)
}

// GetEsClient 获取 ElasticSearch 客户端.
func GetEsClient() *elasticsearch.Client {
	return esClientSingleton.GetEsClient()
}
