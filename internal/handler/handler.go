package handler

import (
	"github.com/lucas/go-rest-api/internal/service"
)

// Handlers agrupa todos os handlers da aplicação
type Handlers struct {
	Auth      *AuthHandler
	Character *CharacterHandler
}

// NewHandlers cria uma instância com todos os handlers
func NewHandlers(services *service.Services) *Handlers {
	return &Handlers{
		Auth:      NewAuthHandler(services.Auth),
		Character: NewCharacterHandler(services.Character),
	}
}
