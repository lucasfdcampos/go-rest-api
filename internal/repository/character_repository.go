package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/lucas/go-rest-api/internal/domain"
)

// CharacterRepository define o contrato para operações com personagens
type CharacterRepository interface {
	// Create cria um novo personagem
	Create(ctx context.Context, character *domain.Character) error

	// FindByID busca personagem por ID
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Character, error)

	// FindByUserID busca todos os personagens de um usuário
	FindByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.Character, error)

	// Update atualiza dados do personagem
	Update(ctx context.Context, character *domain.Character) error

	// Delete deleta personagem (soft delete)
	Delete(ctx context.Context, id uuid.UUID) error

	// List lista todos os personagens com paginação
	List(ctx context.Context, limit, offset int) ([]*domain.Character, error)

	// ListByClass lista personagens por classe
	ListByClass(ctx context.Context, class domain.CharacterClass, limit, offset int) ([]*domain.Character, error)

	// Count retorna total de personagens
	Count(ctx context.Context) (int64, error)

	// CountByUserID retorna total de personagens de um usuário
	CountByUserID(ctx context.Context, userID uuid.UUID) (int64, error)
}
