package resource

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	kratoshttp "github.com/go-kratos/kratos/v3/transport/http"

	osscontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/resource/oss"
	ossconfigcontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/resource/ossconfig"
)

func TestRegisterHTTPIncludesOssConfigGraphQLRoute(t *testing.T) {
	server := kratoshttp.NewServer()

	(&Controllers{OssConfig: ossconfigcontroller.NewController(nil)}).RegisterHTTP(server)
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/v1/resource/ossconfig/graphql", strings.NewReader(`{"query":"{ missing }"}`))
	request.Header.Set("Content-Type", "application/json")
	server.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"errors"`) {
		t.Fatalf("OSS config GraphQL route: status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestRegisterHTTPIncludesOssGraphQLRoute(t *testing.T) {
	server := kratoshttp.NewServer()

	(&Controllers{Oss: osscontroller.NewController(nil)}).RegisterHTTP(server)
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/v1/resource/oss/graphql", strings.NewReader(`{"query":"{ missing }"}`))
	request.Header.Set("Content-Type", "application/json")
	server.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"errors"`) {
		t.Fatalf("OSS GraphQL route: status=%d body=%s", response.Code, response.Body.String())
	}
}
