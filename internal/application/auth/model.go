package auth

// LoginRequest supports login by username or email (exactly one required).
type LoginRequest struct {
	Username string
	Email    string
	Password string
}

// LoginResponse holds tokens and expiry for the client.
type LoginResponse struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64
}
