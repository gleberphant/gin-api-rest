package database

import (
	"fmt"
	"log"

	"github.com/gleberphant/gin-api-rest/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	DB  *gorm.DB
	err error
)

func ConectaComBancoDados() {

	stringConexao := "host=localhost user=root password=root dbname=postgres port=5432 sslmode=disable"
	DB, err = gorm.Open(postgres.Open(stringConexao), &gorm.Config{})
	if err != nil {
		log.Panicf("Erro ao conectar com banco de dados: %v", err)
	}

	fmt.Printf("Automigrate %v \n", models.Aluno{})
	DB.AutoMigrate(&models.Aluno{})
	//return DB
}
