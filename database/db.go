package database

import (
	"log"
	"os"
	"github.com/guilhermeonrails/api-go-gin/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	DB  *gorm.DB
	err error
)

func ConectaComBancoDeDados() {
	endereco := os.Getenv("DB_HOST")
	usuario := os.Getenv("DB_USER")
	senha := os.Getenv("DB_PASSWORD")
	nomeDb := os.Getenv("DB_NAME")
	portaDb := os.Getenv("DB_PORT")

	stringDeConexao := "host=" + endereco +
	" user=" + usuario +
	" password=" + senha +
	" dbname=" + nomeDb +
	" port=" + portaDb +
	" sslmode=disable"
	DB, err = gorm.Open(postgres.Open(stringDeConexao))
	if err != nil {
		log.Panic("Erro ao conectar com banco de dados")
	}

	DB.AutoMigrate(&models.Aluno{}) //nolint:errcheck
}
