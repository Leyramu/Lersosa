package requestlog

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/go-kratos/kratos/v3/middleware"
	kratoslogging "github.com/go-kratos/kratos/v3/middleware/logging"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

const redactedValue = "[REDACTED]"

var sensitiveProtoFields = map[protoreflect.Name]struct{}{
	"access_token":  {},
	"body":          {},
	"captcha_id":    {},
	"client_secret": {},
	"code":          {},
	"email":         {},
	"email_code":    {},
	"headers":       {},
	"header_map":    {},
	"password":      {},
	"phone_number":  {},
	"refresh_token": {},
	"raw_body":      {},
	"secret":        {},
	"secret_key":    {},
	"sms_code":      {},
	"social_code":   {},
	"social_state":  {},
	"token":         {},
	"xcx_code":      {},
}

type requestEnvelope struct {
	original any
}

// Server preserves Kratos request logging while ensuring protobuf credentials
// are removed from the log-only request representation.
func Server(logger *slog.Logger) middleware.Middleware {
	loggingMiddleware := kratoslogging.Server(logger)
	return func(handler middleware.Handler) middleware.Handler {
		loggedHandler := loggingMiddleware(func(ctx context.Context, req any) (any, error) {
			envelope, ok := req.(*requestEnvelope)
			if !ok {
				return handler(ctx, req)
			}
			return handler(ctx, envelope.original)
		})

		return func(ctx context.Context, req any) (any, error) {
			return loggedHandler(ctx, &requestEnvelope{original: req})
		}
	}
}

func (envelope *requestEnvelope) Redact() string {
	return redactArgs(envelope.original)
}

func redactArgs(req any) string {
	if redacter, ok := req.(interface{ Redact() string }); ok {
		return redacter.Redact()
	}
	message, ok := req.(proto.Message)
	if !ok || message == nil || !message.ProtoReflect().IsValid() {
		if stringer, stringerOK := req.(fmt.Stringer); stringerOK {
			return stringer.String()
		}
		return fmt.Sprintf("%+v", req)
	}

	redacted := proto.Clone(message)
	redactMessage(redacted.ProtoReflect())
	return prototext.MarshalOptions{Multiline: false}.Format(redacted)
}

func redactMessage(message protoreflect.Message) {
	message.Range(func(field protoreflect.FieldDescriptor, value protoreflect.Value) bool {
		if _, sensitive := sensitiveProtoFields[field.Name()]; sensitive {
			redactField(message, field)
			return true
		}

		if field.IsList() && field.Kind() == protoreflect.MessageKind {
			list := value.List()
			for index := 0; index < list.Len(); index++ {
				redactMessage(list.Get(index).Message())
			}
			return true
		}
		if field.IsMap() {
			if field.MapValue().Kind() == protoreflect.MessageKind {
				value.Map().Range(func(_ protoreflect.MapKey, item protoreflect.Value) bool {
					redactMessage(item.Message())
					return true
				})
			}
			return true
		}
		if field.Kind() == protoreflect.MessageKind {
			redactMessage(value.Message())
		}
		return true
	})
}

func redactField(message protoreflect.Message, field protoreflect.FieldDescriptor) {
	if field.IsList() || field.IsMap() {
		message.Clear(field)
		return
	}

	switch field.Kind() {
	case protoreflect.StringKind:
		message.Set(field, protoreflect.ValueOfString(redactedValue))
	case protoreflect.BytesKind:
		message.Set(field, protoreflect.ValueOfBytes([]byte(redactedValue)))
	default:
		message.Clear(field)
	}
}
