package v1

import (
	"gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/application/usecases"
	"gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/interfaces/http/handlers/websocket/hub"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, stockGroupController *usecases.StockGroupUseCase, h *hub.Hub) {
	RegisterStockGroupRoutes(router, stockGroupController, h)
}
