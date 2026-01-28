package dto

// RegisterRequest request de registro de usuário
type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Username string `json:"username" binding:"required,min=3,max=50"`
	Password string `json:"password" binding:"required,min=6"`
	FullName string `json:"full_name" binding:"max=100"`
}

// LoginRequest request de login
type LoginRequest struct {
	Login    string `json:"login" binding:"required"` // email ou username
	Password string `json:"password" binding:"required"`
}

// AuthResponse response com token e dados do usuário
type AuthResponse struct {
	Token string      `json:"token"`
	User  UserSummary `json:"user"`
}

// UserSummary dados resumidos do usuário
type UserSummary struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	FullName string `json:"full_name"`
}
