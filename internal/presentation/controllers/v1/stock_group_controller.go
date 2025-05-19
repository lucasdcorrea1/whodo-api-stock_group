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
func RegisterStockGroupRoutes(router *gin.Engine, orderUseCase *usecases.StockGroupUseCase, h *hub.Hub) {
	handler := handlers.NewStockGroupHandler()
	api := router.Group("/api/v1")
	{
		api.POST("/stockgroup", handler.CreateStockGroup)
		api.PUT("/stockgroup/:id", handler.UpdateStockGroup)
		api.DELETE("/stockgroup/:id", handler.DeleteStockGroup)
		api.GET("/stockgroup/:id", handler.GetStockGroupByID)
		api.GET("/stockgroup", handler.GetAllStockGroups)
		api.GET("/api/v1/stockgroup/critical", handler.GetCriticalStockGroups)
	}
}
