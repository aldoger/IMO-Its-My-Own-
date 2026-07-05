package model

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`

	Username string `json:"username"`

	Files       []File  `gorm:"foreignKey:OwnerID"`
	SharedFiles []Share `gorm:"foreignKey:SharedToID"`
}

func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	u.ID = uuid.New()
	return
}

func NewUser(username string) User {
	return User{Username: username}
}
