package service

import (
	"github.com/lucas/go-rest-api/internal/config"
	"github.com/lucas/go-rest-api/internal/repository"
)

// Services agrupa todos os services da aplicação
type Services struct {
	Auth      *AuthService
	Character *CharacterService
}

// NewServices cria uma instância com todos os services
func NewServices(repos *repository.Repositories, cfg *config.Config) *Services {
	return &Services{
		Auth:      NewAuthService(repos.User, cfg),
		Character: NewCharacterService(repos.Character, repos.User),
	}
}
