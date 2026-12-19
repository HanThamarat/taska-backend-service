package database

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func IntialDB() *gorm.DB {

	host 		:= os.Getenv("DB_HOST");
	port 		:= os.Getenv("DB_PORT");
	user 		:= os.Getenv("DB_USER");
	password 	:= os.Getenv("DB_PASSWORD");
	dbname 		:= os.Getenv("DB_DATABASE");

	dns := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable", host, user, password, dbname, port);

	db, err := gorm.Open(postgres.Open(dns), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	});

	if err != nil {
		log.Fatal("⚠️ Failed to connect to database: ", err);
	}

	log.Println("✅ Database connected.");

	return db;
}