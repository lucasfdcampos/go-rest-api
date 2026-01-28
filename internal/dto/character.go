package dto

import "github.com/lucas/go-rest-api/internal/domain"

// CreateCharacterRequest request de criação de personagem
type CreateCharacterRequest struct {
	Name         string                `json:"name" binding:"required,min=3,max=100"`
	Class        domain.CharacterClass `json:"class" binding:"required,oneof=warrior mage ranger rogue cleric"`
	Description  string                `json:"description" binding:"max=500"`
	Strength     int                   `json:"strength" binding:"min=1,max=100"`
	Intelligence int                   `json:"intelligence" binding:"min=1,max=100"`
	Agility      int                   `json:"agility" binding:"min=1,max=100"`
}

// UpdateCharacterRequest request de atualização de personagem
type UpdateCharacterRequest struct {
	Name         *string `json:"name" binding:"omitempty,min=3,max=100"`
	Description  *string `json:"description" binding:"omitempty,max=500"`
	Strength     *int    `json:"strength" binding:"omitempty,min=1,max=100"`
	Intelligence *int    `json:"intelligence" binding:"omitempty,min=1,max=100"`
	Agility      *int    `json:"agility" binding:"omitempty,min=1,max=100"`
}

// CharacterResponse response com dados do personagem
type CharacterResponse struct {
	ID           string `json:"id"`
	UserID       string `json:"user_id"`
	Name         string `json:"name"`
	Class        string `json:"class"`
	Level        int    `json:"level"`
	Health       int    `json:"health"`
	Mana         int    `json:"mana"`
	Strength     int    `json:"strength"`
	Intelligence int    `json:"intelligence"`
	Agility      int    `json:"agility"`
	Description  string `json:"description"`
	IsActive     bool   `json:"is_active"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}
