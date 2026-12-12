package timeout

import (
	"context"
	"net/http"
	"time"

	"google.golang.org/protobuf/types/known/durationpb"

	graphqltransport "github.com/leyramu/lersosa/pkg/graphql"
)

type Settings interface {
	GetTimeout() *durationpb.Duration
}

type Interceptor struct {
	timeout time.Duration
}

func NewInterceptor(settings Settings) *Interceptor {
	var timeout time.Duration
	if settings.GetTimeout() != nil {
		timeout = settings.GetTimeout().AsDuration()
	}
	return &Interceptor{timeout: timeout}
}

func (interceptor *Interceptor) Filter(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if interceptor.timeout <= 0 || graphqltransport.IsMultipartRequest(r) || graphqltransport.IsSSERequest(r) {
			next.ServeHTTP(w, r)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), interceptor.timeout)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
