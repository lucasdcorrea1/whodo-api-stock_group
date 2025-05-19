package v1

import (
	"gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/application/usecases"
	// "gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/domain/models"
	// "gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/infra/services/websocketservice"
	"gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/interfaces/http/handlers"
	"gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/interfaces/http/handlers/websocket/hub"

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
