package main

import (
	"fmt"
	"gofeedback/internal/client"
	"gofeedback/internal/config"
	"gofeedback/internal/controller"
	"gofeedback/internal/repository"
	"gofeedback/internal/usecase"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func init() {
	if err := godotenv.Load(".env"); err != nil {
		fmt.Println("⚠️  .env não encontrado, usando variáveis do ambiente")
	}
}

func main() {

	server := gin.Default()
	server.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:4200"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	config.Init()

	notifClient := client.NewNotificationClient(
		os.Getenv("AZURE_FUNCTION_URL"),
		os.Getenv("AZURE_FUNCTION_KEY"),
	)

	repo := repository.NewAvaliacaoRepository(config.DB)
	auc := usecase.NewAvaliacaoUseCase(repo, notifClient)
	ac := controller.NewAvaliacaoController(auc)

	server.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	server.POST("/avaliacao", ac.CreateAvaliacao)
	server.GET("/intervalos", ac.GetNotasPorIntervalo)

	err := server.Run(":8080")
	if err != nil {
		return
	}
}
