package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/lucas/go-rest-api/internal/domain"
	"gorm.io/gorm"
)

// characterRepository implementação concreta do CharacterRepository usando GORM
type characterRepository struct {
	db *gorm.DB
}

// NewCharacterRepository cria uma nova instância do repositório de personagens
func NewCharacterRepository(db *gorm.DB) CharacterRepository {
	return &characterRepository{db: db}
}

// Create cria um novo personagem
func (r *characterRepository) Create(ctx context.Context, character *domain.Character) error {
	if err := r.db.WithContext(ctx).Create(character).Error; err != nil {
		return fmt.Errorf("erro ao criar personagem: %w", err)
	}
	return nil
}

// FindByID busca personagem por ID (com preload do usuário)
func (r *characterRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Character, error) {
	var character domain.Character
	if err := r.db.WithContext(ctx).
		Preload("User").
		First(&character, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("personagem não encontrado")
		}
		return nil, fmt.Errorf("erro ao buscar personagem: %w", err)
	}
	return &character, nil
}

// FindByUserID busca todos os personagens de um usuário
func (r *characterRepository) FindByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.Character, error) {
	var characters []*domain.Character
	if err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&characters).Error; err != nil {
		return nil, fmt.Errorf("erro ao buscar personagens do usuário: %w", err)
	}
	return characters, nil
}

// Update atualiza dados do personagem
func (r *characterRepository) Update(ctx context.Context, character *domain.Character) error {
	if err := r.db.WithContext(ctx).Save(character).Error; err != nil {
		return fmt.Errorf("erro ao atualizar personagem: %w", err)
	}
	return nil
}

// Delete deleta personagem (soft delete)
func (r *characterRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.db.WithContext(ctx).Delete(&domain.Character{}, "id = ?", id).Error; err != nil {
		return fmt.Errorf("erro ao deletar personagem: %w", err)
	}
	return nil
}

// List lista todos os personagens com paginação
func (r *characterRepository) List(ctx context.Context, limit, offset int) ([]*domain.Character, error) {
	var characters []*domain.Character
	if err := r.db.WithContext(ctx).
		Preload("User").
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&characters).Error; err != nil {
		return nil, fmt.Errorf("erro ao listar personagens: %w", err)
	}
	return characters, nil
}

// ListByClass lista personagens por classe
func (r *characterRepository) ListByClass(ctx context.Context, class domain.CharacterClass, limit, offset int) ([]*domain.Character, error) {
	var characters []*domain.Character
	if err := r.db.WithContext(ctx).
		Preload("User").
		Where("class = ?", class).
		Limit(limit).
		Offset(offset).
		Order("level DESC, created_at DESC").
		Find(&characters).Error; err != nil {
		return nil, fmt.Errorf("erro ao listar personagens por classe: %w", err)
	}
	return characters, nil
}

// Count retorna total de personagens
func (r *characterRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&domain.Character{}).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("erro ao contar personagens: %w", err)
	}
	return count, nil
}

// CountByUserID retorna total de personagens de um usuário
func (r *characterRepository) CountByUserID(ctx context.Context, userID uuid.UUID) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&domain.Character{}).
		Where("user_id = ?", userID).
		Count(&count).Error; err != nil {
		return 0, fmt.Errorf("erro ao contar personagens do usuário: %w", err)
	}
	return count, nil
}
