package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/lucas/go-rest-api/internal/domain"
)

// UserRepository define o contrato para operações com usuários
type UserRepository interface {
	// Create cria um novo usuário
	Create(ctx context.Context, user *domain.User) error

	// FindByID busca usuário por ID
	FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error)

	// FindByEmail busca usuário por email
	FindByEmail(ctx context.Context, email string) (*domain.User, error)

	// FindByUsername busca usuário por username
	FindByUsername(ctx context.Context, username string) (*domain.User, error)

	// Update atualiza dados do usuário
	Update(ctx context.Context, user *domain.User) error

	// Delete deleta usuário (soft delete)
	Delete(ctx context.Context, id uuid.UUID) error

	// List lista todos os usuários com paginação
	List(ctx context.Context, limit, offset int) ([]*domain.User, error)

	// Count retorna total de usuários
	Count(ctx context.Context) (int64, error)
}
