package store

import (
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func Open(DSN string) (*gorm.DB, error) {
	return gorm.Open(mysql.Open(DSN), &gorm.Config{
		TranslateError: true,
	})
}
