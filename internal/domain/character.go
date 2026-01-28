package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CharacterClass tipos de classe de personagem
type CharacterClass string

const (
	ClassWarrior CharacterClass = "warrior"
	ClassMage    CharacterClass = "mage"
	ClassRanger  CharacterClass = "ranger"
	ClassRogue   CharacterClass = "rogue"
	ClassCleric  CharacterClass = "cleric"
)

// Character representa um personagem criado por um usuário
type Character struct {
	ID           uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID       uuid.UUID      `gorm:"type:uuid;not null;index" json:"user_id"`
	Name         string         `gorm:"not null;size:100" json:"name"`
	Class        CharacterClass `gorm:"type:varchar(20);not null" json:"class"`
	Level        int            `gorm:"default:1;check:level >= 1 AND level <= 100" json:"level"`
	Health       int            `gorm:"default:100;check:health >= 0" json:"health"`
	Mana         int            `gorm:"default:50;check:mana >= 0" json:"mana"`
	Strength     int            `gorm:"default:10;check:strength >= 1" json:"strength"`
	Intelligence int            `gorm:"default:10;check:intelligence >= 1" json:"intelligence"`
	Agility      int            `gorm:"default:10;check:agility >= 1" json:"agility"`
	Description  string         `gorm:"type:text" json:"description"`
	IsActive     bool           `gorm:"default:true" json:"is_active"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	// Relacionamentos
	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// BeforeCreate hook para garantir UUID antes de criar
func (c *Character) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}

// TableName especifica o nome da tabela
func (Character) TableName() string {
	return "characters"
}

// ValidClasses retorna as classes válidas
func ValidClasses() []CharacterClass {
	return []CharacterClass{
		ClassWarrior,
		ClassMage,
		ClassRanger,
		ClassRogue,
		ClassCleric,
	}
}
