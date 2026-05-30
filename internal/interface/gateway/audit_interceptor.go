package gateway

import (
	"context"
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/suncade/gogenesis/internal/application/auditlog"
	"github.com/suncade/gogenesis/internal/container"
	"github.com/suncade/gogenesis/internal/pkg/authctx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const maxRequestBodySnapLen = 2048

// passwordFieldRegex for desensitizing password fields in request body
var passwordFieldRegex = regexp.MustCompile(`"(?i)(password|new_password|old_password|password_confirm|new_password_confirm)"\s*:\s*"[^"]*"`)

// AuditInterceptor writes the audit log after the request is completed, all fields that can be written in the table will be written
func AuditInterceptor(c *container.Container) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		duration := time.Since(start).Milliseconds()

		in := auditlog.CreateInput{
			Action:         info.FullMethod,
			ResourceType:   deriveResourceType(info.FullMethod),
			ResourceID:     tryExtractResourceID(req),
			DurationMs:     duration,
			ResponseStatus: "OK",
			ResponseCode:   0,
		}
		if err != nil {
			if st, ok := status.FromError(err); ok {
				in.ResponseStatus = st.Code().String()
				in.ResponseCode = int32(st.Code())
				in.ErrorMessage = st.Message()
			} else {
				in.ResponseStatus = "Unknown"
				in.ErrorMessage = err.Error()
			}
		}
		if userID, ok := authctx.UserID(ctx); ok {
			in.OperatorUUID = userID
			// OperatorName
		}
		if md, ok := metadata.FromIncomingContext(ctx); ok {
			if v := md.Get("x-forwarded-for"); len(v) > 0 && v[0] != "" {
				in.IPAddress = v[0]
			} else if v := md.Get("x-real-ip"); len(v) > 0 && v[0] != "" {
				in.IPAddress = v[0]
			}
			if v := md.Get("user-agent"); len(v) > 0 && v[0] != "" {
				in.UserAgent = v[0]
			}
			if v := md.Get("grpcgateway-path"); len(v) > 0 && v[0] != "" {
				in.RequestPath = v[0]
			}
			if v := md.Get("grpcgateway-http-method"); len(v) > 0 && v[0] != "" {
				in.HTTPMethod = v[0]
			} else if v := md.Get("x-http-method"); len(v) > 0 && v[0] != "" {
				in.HTTPMethod = v[0]
			}
		}
		in.RequestBodySnap = buildRequestBodySnap(req)
		_ = c.AuditLogUsecase.Create(ctx, in)
		return resp, err
	}
}

// deriveResourceType derive resource type from gRPC FullMethod, e.g. /user.UserService/Create -> user
func deriveResourceType(fullMethod string) string {
	s := strings.TrimPrefix(fullMethod, "/")
	if idx := strings.Index(s, "."); idx > 0 {
		return s[:idx]
	}
	return s
}

// tryExtractResourceID try to extract resource ID from common requests (e.g. uuid, id) for audit enrichment; if not found, return empty string
func tryExtractResourceID(req any) string {
	if req == nil {
		return ""
	}
	type withUUID interface{ GetUuid() string }
	type withUserUUID interface{ GetUserUuid() string }
	type withID interface{ GetId() int64 }
	switch r := req.(type) {
	case withUUID:
		return strings.TrimSpace(r.GetUuid())
	case withUserUUID:
		return strings.TrimSpace(r.GetUserUuid())
	case withID:
		if id := r.GetId(); id > 0 {
			return strconv.FormatInt(id, 10)
		}
	}
	return ""
}

// buildRequestBodySnap build request body summary after desensitization and truncation, for audit troubleshooting; if failed or empty, return empty string
func buildRequestBodySnap(req any) string {
	if req == nil {
		return ""
	}
	raw, err := json.Marshal(req)
	if err != nil {
		return ""
	}
	s := passwordFieldRegex.ReplaceAllString(string(raw), `"$1":"***"`)
	if len(s) > maxRequestBodySnapLen {
		s = s[:maxRequestBodySnapLen-3] + "..."
	}
	return s
}
