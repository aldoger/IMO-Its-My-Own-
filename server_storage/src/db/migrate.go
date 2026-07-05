package db

import (
	"fmt"
	"imo-server-storage/src/model"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	fmt.Println("Migrating...")

	if err := db.AutoMigrate(&model.User{}); err != nil {
		return err
	}

	if err := db.AutoMigrate(&model.File{}); err != nil {
		return err
	}

	if err := db.AutoMigrate(&model.Share{}); err != nil {
		return err
	}

	fmt.Println("Migrate success!")
	return nil
}
