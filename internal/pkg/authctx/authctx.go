package authctx

import "context"

type contextKey struct{}

type userInfo struct {
	UserID string
	Roles  []string
}

// WithUser attaches user id and roles to ctx.
func WithUser(ctx context.Context, userID string, roles []string) context.Context {
	return context.WithValue(ctx, contextKey{}, &userInfo{UserID: userID, Roles: roles})
}

// UserID returns the current user id from ctx and true if present.
func UserID(ctx context.Context) (string, bool) {
	u, ok := ctx.Value(contextKey{}).(*userInfo)
	if !ok || u == nil {
		return "", false
	}
	return u.UserID, true
}

// Roles returns the current user roles from ctx and true if present.
func Roles(ctx context.Context) ([]string, bool) {
	u, ok := ctx.Value(contextKey{}).(*userInfo)
	if !ok || u == nil {
		return nil, false
	}
	return u.Roles, true
}

// HasRole returns true if the current user has the given role.
func HasRole(ctx context.Context, role string) bool {
	roles, ok := Roles(ctx)
	if !ok {
		return false
	}
	for _, r := range roles {
		if r == role {
			return true
		}
	}
	return false
}

// MustUserID returns the current user id or panics. Use only when auth is guaranteed.
func MustUserID(ctx context.Context) string {
	id, ok := UserID(ctx)
	if !ok {
		panic("authctx: no user in context")
	}
	return id
}
