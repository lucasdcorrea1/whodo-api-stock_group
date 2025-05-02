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
