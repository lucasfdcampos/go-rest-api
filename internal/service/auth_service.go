package service

import (
	"context"
	"fmt"

	"github.com/lucas/go-rest-api/internal/config"
	"github.com/lucas/go-rest-api/internal/domain"
	"github.com/lucas/go-rest-api/internal/dto"
	"github.com/lucas/go-rest-api/internal/repository"
	"github.com/lucas/go-rest-api/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
)

// AuthService gerencia autenticação e autorização
type AuthService struct {
	userRepo repository.UserRepository
	cfg      *config.Config
}

// NewAuthService cria nova instância do serviço de autenticação
func NewAuthService(userRepo repository.UserRepository, cfg *config.Config) *AuthService {
	return &AuthService{
		userRepo: userRepo,
		cfg:      cfg,
	}
}

// Register registra um novo usuário
func (s *AuthService) Register(ctx context.Context, req dto.RegisterRequest) (*dto.AuthResponse, error) {
	// Verificar se email já existe
	if _, err := s.userRepo.FindByEmail(ctx, req.Email); err == nil {
		return nil, fmt.Errorf("email já está em uso")
	}

	// Verificar se username já existe
	if _, err := s.userRepo.FindByUsername(ctx, req.Username); err == nil {
		return nil, fmt.Errorf("username já está em uso")
	}

	// Hash da senha
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("erro ao processar senha: %w", err)
	}

	// Criar usuário
	user := &domain.User{
		Email:    req.Email,
		Username: req.Username,
		Password: string(hashedPassword),
		FullName: req.FullName,
		IsActive: true,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("erro ao criar usuário: %w", err)
	}

	// Gerar token JWT
	token, err := jwt.GenerateToken(
		user.ID,
		user.Username,
		user.Email,
		s.cfg.JWT.Secret,
		s.cfg.JWT.Expiration,
	)
	if err != nil {
		return nil, fmt.Errorf("erro ao gerar token: %w", err)
	}

	return &dto.AuthResponse{
		Token: token,
		User: dto.UserSummary{
			ID:       user.ID.String(),
			Username: user.Username,
			Email:    user.Email,
			FullName: user.FullName,
		},
	}, nil
}

// Login autentica um usuário
func (s *AuthService) Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error) {
	// Buscar usuário por email ou username
	var user *domain.User
	var err error

	// Tentar buscar por email primeiro
	user, err = s.userRepo.FindByEmail(ctx, req.Login)
	if err != nil {
		// Se não encontrou por email, tentar por username
		user, err = s.userRepo.FindByUsername(ctx, req.Login)
		if err != nil {
			return nil, fmt.Errorf("credenciais inválidas")
		}
	}

	// Verificar se usuário está ativo
	if !user.IsActive {
		return nil, fmt.Errorf("usuário inativo")
	}

	// Verificar senha
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, fmt.Errorf("credenciais inválidas")
	}

	// Gerar token JWT
	token, err := jwt.GenerateToken(
		user.ID,
		user.Username,
		user.Email,
		s.cfg.JWT.Secret,
		s.cfg.JWT.Expiration,
	)
	if err != nil {
		return nil, fmt.Errorf("erro ao gerar token: %w", err)
	}

	return &dto.AuthResponse{
		Token: token,
		User: dto.UserSummary{
			ID:       user.ID.String(),
			Username: user.Username,
			Email:    user.Email,
			FullName: user.FullName,
		},
	}, nil
}

// ValidateToken valida um token JWT e retorna os dados do usuário
func (s *AuthService) ValidateToken(tokenString string) (*jwt.Claims, error) {
	claims, err := jwt.ValidateToken(tokenString, s.cfg.JWT.Secret)
	if err != nil {
		return nil, fmt.Errorf("token inválido: %w", err)
	}
	return claims, nil
}
