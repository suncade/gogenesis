package gateway

import (
	"context"
	"strings"

	"github.com/suncade/gogenesis/internal/container"
	"github.com/suncade/gogenesis/internal/pkg/authctx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// AuthMiddleware is the main gRPC authentication & basic authorization interceptor.
// It verifies JWT access tokens, checks blacklist, injects user info into context,
// and enforces simple method-level admin-only rules.
func AuthMiddleware(c *container.Container) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		fullMethod := info.FullMethod

		// Exempt methods (no auth required)
		if isExemptMethod(fullMethod) {
			return handler(ctx, req)
		}

		// Extract Authorization: Bearer <token>
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}
		authHeaders := md.Get("authorization")
		if len(authHeaders) == 0 {
			authHeaders = md.Get("Authorization")
		}
		if len(authHeaders) == 0 {
			return nil, status.Error(codes.Unauthenticated, "missing authorization header")
		}

		parts := strings.SplitN(authHeaders[0], " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
			return nil, status.Error(codes.Unauthenticated, "invalid authorization header")
		}
		tokenStr := strings.TrimSpace(parts[1])
		if tokenStr == "" {
			return nil, status.Error(codes.Unauthenticated, "empty bearer token")
		}

		// Parse and validate access token
		userID, roles, jti, err := c.TokenManager.ParseAccessToken(tokenStr)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, "invalid or expired token")
		}

		// Check blacklist
		blacklisted, err := c.TokenStore.IsBlacklisted(ctx, jti)
		if err != nil {
			return nil, status.Error(codes.Internal, "failed to verify token status")
		}
		if blacklisted {
			return nil, status.Error(codes.Unauthenticated, "token revoked")
		}

		// Inject user info into context
		ctx = authctx.WithUser(ctx, userID, roles)

		// Method-level admin-only checks
		if isAdminOnlyMethod(fullMethod) && !authctx.HasRole(ctx, "admin") {
			return nil, status.Error(codes.PermissionDenied, "admin role required")
		}
		// only admin or audit role can call the audit export
		if isAuditExportOnlyMethod(fullMethod) && !authctx.HasRole(ctx, "admin") && !authctx.HasRole(ctx, "audit") {
			return nil, status.Error(codes.PermissionDenied, "admin or audit role required to export logs")
		}

		return handler(ctx, req)
	}
}

// isExemptMethod returns true for methods that do not require authentication.
func isExemptMethod(fullMethod string) bool {
	switch fullMethod {
	// Auth service: login / refresh / logout
	case "/auth.AuthService/Login",
		"/auth.AuthService/RefreshToken",
		"/auth.AuthService/Logout":
		return true
	// Health check is public
	case "/health_check.HealthCheckService/HealthCheck":
		return true
	default:
		return false
	}
}

// isAdminOnlyMethod returns true for methods that require admin role.
func isAdminOnlyMethod(fullMethod string) bool {
	switch fullMethod {
	// User creation & reset password
	case "/user.UserService/Create",
		"/user.UserService/ResetPassword":
		return true
	// Managing user roles
	case "/role.RoleService/SetUserRoles":
		return true
	// only admin can operate the creation, update, and deletion of roles (including ListRoles to get all roles)
	case "/role.RoleService/ListRoles",
		"/role.RoleService/GetRole",
		"/role.RoleService/CreateRole",
		"/role.RoleService/UpdateRole",
		"/role.RoleService/DeleteRole":
		return true
	default:
		return false
	}
}

// isAuditExportOnlyMethod returns the methods that require admin or audit role to call (export audit logs)
func isAuditExportOnlyMethod(fullMethod string) bool {
	return fullMethod == "/audit_log.AuditLogService/ExportAuditLogs"
}
