package v1

import (
	"GoModuleStockGroup/internal/application/usecases"
	// "GoModuleStockGroup/internal/domain/models"
	// "GoModuleStockGroup/internal/infra/services/websocketservice"
	"GoModuleStockGroup/internal/interfaces/http/handlers"
	"GoModuleStockGroup/internal/interfaces/http/handlers/websocket/hub"

	"github.com/gin-gonic/gin"
)

// RegisterOrderRoutes registra as rotas de CRUD para orders.
func RegisterStockGroupMovementRoutes(router *gin.Engine, stockMovementUseCase *usecases.StockGroupUseCase, h *hub.Hub) {
	handler := handlers.NewStockMovementHandler()

	api := router.Group("/api/v1/stockgroup")
	{
		api.POST("/movement", handler.CreateStockMovement)
		api.GET("/movement/:id", handler.GetMovementsByGroup)
		api.GET("/movement", handler.GetStockMovements)
	}
}
