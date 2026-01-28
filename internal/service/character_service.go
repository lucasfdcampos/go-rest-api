package service

import (
	"context"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"github.com/lucas/go-rest-api/internal/domain"
	"github.com/lucas/go-rest-api/internal/dto"
	"github.com/lucas/go-rest-api/internal/logger"
	"github.com/lucas/go-rest-api/internal/repository"
	"github.com/sirupsen/logrus"
)

// CharacterService gerencia lógica de negócio de personagens
type CharacterService struct {
	characterRepo repository.CharacterRepository
	userRepo      repository.UserRepository
}

// NewCharacterService cria nova instância do serviço de personagens
func NewCharacterService(characterRepo repository.CharacterRepository, userRepo repository.UserRepository) *CharacterService {
	return &CharacterService{
		characterRepo: characterRepo,
		userRepo:      userRepo,
	}
}

// Create cria um novo personagem
func (s *CharacterService) Create(ctx context.Context, userID uuid.UUID, req dto.CreateCharacterRequest) (*dto.CharacterResponse, error) {
	// Verificar se usuário existe
	if _, err := s.userRepo.FindByID(ctx, userID); err != nil {
		return nil, fmt.Errorf("usuário não encontrado")
	}

	// Limitar número de personagens por usuário (regra de negócio)
	count, err := s.characterRepo.CountByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if count >= 3 {
		return nil, fmt.Errorf("limite de 3 personagens por usuário atingido")
	}

	// Calcular atributos iniciais baseados na classe
	character := &domain.Character{
		UserID:       userID,
		Name:         req.Name,
		Class:        req.Class,
		Level:        1,
		Description:  req.Description,
		Strength:     req.Strength,
		Intelligence: req.Intelligence,
		Agility:      req.Agility,
		IsActive:     true,
	}

	// Calcular Health e Mana baseado na classe (regra de negócio)
	s.calculateInitialStats(character)

	if err := s.characterRepo.Create(ctx, character); err != nil {
		return nil, fmt.Errorf("erro ao criar personagem: %w", err)
	}

	logger.Info("Personagem criado", logrus.Fields{
		"character_id": character.ID.String(),
		"user_id":      userID.String(),
		"name":         character.Name,
		"class":        character.Class,
	})

	return s.toDTO(character), nil
}

// calculateInitialStats calcula stats iniciais baseado na classe
func (s *CharacterService) calculateInitialStats(char *domain.Character) {
	baseHealth := 100
	baseMana := 50

	switch char.Class {
	case domain.ClassWarrior:
		char.Health = baseHealth + (char.Strength * 5)
		char.Mana = baseMana
	case domain.ClassMage:
		char.Health = baseHealth
		char.Mana = baseMana + (char.Intelligence * 5)
	case domain.ClassRanger:
		char.Health = baseHealth + (char.Agility * 3)
		char.Mana = baseMana + (char.Intelligence * 2)
	case domain.ClassRogue:
		char.Health = baseHealth + (char.Agility * 4)
		char.Mana = baseMana
	case domain.ClassCleric:
		char.Health = baseHealth + (char.Strength * 2)
		char.Mana = baseMana + (char.Intelligence * 4)
	}
}

// FindByID busca personagem por ID
func (s *CharacterService) FindByID(ctx context.Context, id uuid.UUID) (*dto.CharacterResponse, error) {
	character, err := s.characterRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.toDTO(character), nil
}

// FindByUserID busca todos os personagens de um usuário (com concorrência)
func (s *CharacterService) FindByUserID(ctx context.Context, userID uuid.UUID) ([]*dto.CharacterResponse, error) {
	characters, err := s.characterRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Usar concorrência para converter múltiplos personagens em DTOs
	return s.toDTOsConcurrent(characters), nil
}

// toDTOsConcurrent converte personagens para DTOs usando goroutines (CONCORRÊNCIA!)
func (s *CharacterService) toDTOsConcurrent(characters []*domain.Character) []*dto.CharacterResponse {
	if len(characters) == 0 {
		return []*dto.CharacterResponse{}
	}

	// Canal para coletar resultados
	results := make(chan *dto.CharacterResponse, len(characters))
	var wg sync.WaitGroup

	// Processar cada personagem em uma goroutine separada
	for _, char := range characters {
		wg.Add(1)
		go func(c *domain.Character) {
			defer wg.Done()
			results <- s.toDTO(c)
		}(char)
	}

	// Aguardar todas as goroutines terminarem
	go func() {
		wg.Wait()
		close(results)
	}()

	// Coletar resultados
	dtos := make([]*dto.CharacterResponse, 0, len(characters))
	for dto := range results {
		dtos = append(dtos, dto)
	}

	return dtos
}

// Update atualiza dados de um personagem
func (s *CharacterService) Update(ctx context.Context, id uuid.UUID, userID uuid.UUID, req dto.UpdateCharacterRequest) (*dto.CharacterResponse, error) {
	// Buscar personagem
	character, err := s.characterRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Verificar se personagem pertence ao usuário
	if character.UserID != userID {
		return nil, fmt.Errorf("personagem não pertence ao usuário")
	}

	// Atualizar apenas campos fornecidos
	if req.Name != nil {
		character.Name = *req.Name
	}
	if req.Description != nil {
		character.Description = *req.Description
	}
	if req.Strength != nil {
		character.Strength = *req.Strength
	}
	if req.Intelligence != nil {
		character.Intelligence = *req.Intelligence
	}
	if req.Agility != nil {
		character.Agility = *req.Agility
	}

	// Recalcular stats se atributos mudaram
	s.calculateInitialStats(character)

	if err := s.characterRepo.Update(ctx, character); err != nil {
		return nil, err
	}

	logger.Info("Personagem atualizado", logrus.Fields{
		"character_id": character.ID.String(),
		"user_id":      userID.String(),
	})

	return s.toDTO(character), nil
}

// Delete deleta um personagem
func (s *CharacterService) Delete(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	// Buscar personagem
	character, err := s.characterRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	// Verificar se personagem pertence ao usuário
	if character.UserID != userID {
		return fmt.Errorf("personagem não pertence ao usuário")
	}

	if err := s.characterRepo.Delete(ctx, id); err != nil {
		return err
	}

	logger.Info("Personagem deletado", logrus.Fields{
		"character_id": id.String(),
		"user_id":      userID.String(),
	})

	return nil
}

// List lista personagens com paginação
func (s *CharacterService) List(ctx context.Context, limit, offset int) ([]*dto.CharacterResponse, error) {
	characters, err := s.characterRepo.List(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	return s.toDTOsConcurrent(characters), nil
}

// toDTO converte domain.Character para dto.CharacterResponse
func (s *CharacterService) toDTO(char *domain.Character) *dto.CharacterResponse {
	return &dto.CharacterResponse{
		ID:           char.ID.String(),
		UserID:       char.UserID.String(),
		Name:         char.Name,
		Class:        string(char.Class),
		Level:        char.Level,
		Health:       char.Health,
		Mana:         char.Mana,
		Strength:     char.Strength,
		Intelligence: char.Intelligence,
		Agility:      char.Agility,
		Description:  char.Description,
		IsActive:     char.IsActive,
		CreatedAt:    char.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:    char.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
