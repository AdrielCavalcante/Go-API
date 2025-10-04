package db

import (
	"log"
	"os"

	"go-api/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	dsn := getEnvOrDefault(
		"DATABASE_URL",
		"root:@tcp(127.0.0.1:3306)/api-go?charset=utf8mb4&parseTime=True&loc=Local",
	)

	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Falha ao conectar no banco: ", err)
	}

	DB = database
	log.Println("Conectado ao banco com sucesso!")

	// Auto Migration
	err = database.AutoMigrate(&model.User{}, &model.Post{})
	if err != nil {
		log.Fatal("Falha na migração das tabelas: ", err)
	}
	log.Println("Migração das tabelas realizada com sucesso!")
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
