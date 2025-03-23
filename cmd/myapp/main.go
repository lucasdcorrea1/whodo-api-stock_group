package main

import (
	"log"
	"net/http"

	"GoModuleStockGroup/internal/app"
	"GoModuleStockGroup/internal/application/usecases"
	"GoModuleStockGroup/internal/interfaces/http/handlers/websocket/hub"
	"GoModuleStockGroup/internal/persistence/database"
	"GoModuleStockGroup/internal/persistence/repositories"
	v1 "GoModuleStockGroup/internal/presentation/controllers/v1"

	_ "GoModuleStockGroup/docs" // Documentação gerada pelo swag

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Carrega as variáveis de ambiente e inicializa o banco de dados
	app.LoadEnv()
	database.InitDB()

	// Cria o router do Gin e configura os middlewares
	r := gin.Default()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	hubInstance := hub.NewHub()
	go hubInstance.Run()

	// Cria a implementação do repositório e use case para Order
	stockGroupRepo := repositories.NewStockGroupRepository()
	stockGroupUseCase := usecases.NewStockGroupUseCase(stockGroupRepo)
	v1.RegisterStockGroupRoutes(r, stockGroupUseCase, hubInstance)
	v1.RegisterStockGroupMovementRoutes(r, stockGroupUseCase, hubInstance)

	log.Println("API is running on port 8090")
	if err := r.Run(":8090"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
