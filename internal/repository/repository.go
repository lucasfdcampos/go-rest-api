package repository

import "gorm.io/gorm"

// Repositories agrupa todos os repositories da aplicação
type Repositories struct {
	User      UserRepository
	Character CharacterRepository
}

// NewRepositories cria uma instância com todos os repositories
func NewRepositories(db *gorm.DB) *Repositories {
	return &Repositories{
		User:      NewUserRepository(db),
		Character: NewCharacterRepository(db),
	}
}
