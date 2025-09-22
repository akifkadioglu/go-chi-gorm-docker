package database

import (
	"log"

	"github.com/akifkadioglu/starter/app/infra/entities"
	"gorm.io/gorm"
)

var (
	db  *gorm.DB
	err error
)

func InitDB(host string, port int, user, password, dbname, sslMode string) {
	db, err = pg(host, port, user, password, dbname, sslMode)
	if err != nil {
		panic(err)
	}

	db.AutoMigrate(
		&entities.User{},
	)
	setup()
	log.Println("Database is ready")
}

func GetDB() *gorm.DB {
	return db
}

func setup() {

}
