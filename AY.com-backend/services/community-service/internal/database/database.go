package database

import (
	"fmt"
	"log"
	"os"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB() *gorm.DB {
	dsn := utils.EnvOr("COMMUNITY_DATABASE_DSN", "host=community-db user=postgres password=postgres dbname=community-service-db port=5432 sslmode=disable TimeZone=Asia/Shanghai")

	var db *gorm.DB
	var err error

	for i := 0; i < 5; i++ {
		db, err = gorm.Open(postgres.Open(dsn), utils.GormConfig(os.Stdout))
		if err == nil {
			break
		}
		fmt.Printf("Retrying to connect to DB... (%d/5)\n", i+1)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatalf("[error] failed to initialize database, got error %v\n", err)
		panic("Failed to connect database")
	}

	return db
}
