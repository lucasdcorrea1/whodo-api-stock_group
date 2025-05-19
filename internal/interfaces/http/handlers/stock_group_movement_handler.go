package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/application/usecases"
	"gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/domain/models"
	"gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/persistence/repositories"
	// "gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/infrastructure/repositories"
	// "gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/utils"
)

type StockMovementHandler struct {
	UseCase *usecases.StockMovementUseCase
}

func NewStockMovementHandler() *StockMovementHandler {
	// Inicialize os repositórios necessários
	movementRepo := repositories.NewStockMovementRepository()
	groupRepo := repositories.NewStockGroupRepository()
	useCase := usecases.NewStockMovementUseCase(movementRepo, groupRepo)
	return &StockMovementHandler{
		UseCase: useCase,
	}
}

// CreateStockMovement registra um movimento de estoque e atualiza o estoque final do grupo
func (h *StockMovementHandler) CreateStockMovement(c *gin.Context) {
	// claims, err := utils.GetUserClaims(c)
	// if err != nil {
	// 	c.JSON(http.StatusUnauthorized, gin.H{"error": "User claims not found"})
	// 	return
	// }

	var movement models.StockMovement
	if err := c.ShouldBindJSON(&movement); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// movement.AlteredById = &claims.Sub
	// movement.AlteredBy = &claims.Email
	movement.MovementDate = time.Now() // Ajuste conforme sua implementação

	if err := h.UseCase.CreateMovement(&movement, "default"); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, movement)
}

// GetMovementsByGroup retorna todas as movimentações de um grupo de estoque específico.
func (h *StockMovementHandler) GetMovementsByGroup(c *gin.Context) {
	idParam := c.Param("id")
	stockGroupID, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID do grupo inválido"})
		return
	}

	movements, err := h.UseCase.GetMovementsByGroup(uint(stockGroupID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, movements)
}

// GetStockMovements retorna os movimentos com possibilidade de filtros.
// Exemplos de query params: stock_group_id, origin, movementType (entrada ou saída), limit, offset.
func (h *StockMovementHandler) GetStockMovements(c *gin.Context) {
	// Coleta parâmetros opcionais
	stockGroupIDStr := c.Query("stock_group_id")
	origin := c.Query("origin")
	movementType := c.Query("movementType") // "entrada", "saida" ou vazio
	limitStr := c.Query("limit")
	offsetStr := c.Query("offset")

	var stockGroupID uint
	if stockGroupIDStr != "" {
		if id, err := strconv.Atoi(stockGroupIDStr); err == nil {
			stockGroupID = uint(id)
		}
	}

	limit := 20 // valor padrão
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	offset := 0
	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil {
			offset = o
		}
	}

	movements, total, err := h.UseCase.GetStockMovements(stockGroupID, origin, movementType, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"movements":  movements,
		"totalCount": total,
	})
}
