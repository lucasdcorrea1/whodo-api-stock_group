package v1

import (
	"GoModuleStockGroup/internal/application/usecases"
	"GoModuleStockGroup/internal/interfaces/http/handlers/websocket/hub"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, stockGroupController *usecases.StockGroupUseCase, h *hub.Hub) {
	RegisterStockGroupRoutes(router, stockGroupController, h)
}
