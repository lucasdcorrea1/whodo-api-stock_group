package handlers

import (
	"net/http"
	"strconv"

	"gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/application/usecases"
	"gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/domain/models"
	"gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/persistence/repositories"

	"github.com/gin-gonic/gin"
)

// StockGroupHandler agrupa os casos de uso para facilitar a injeção.
type StockGroupHandler struct {
	UseCase *usecases.StockGroupUseCase
}

func NewStockGroupHandler() *StockGroupHandler {
	repo := repositories.NewStockGroupRepository()
	useCase := usecases.NewStockGroupUseCase(repo)
	return &StockGroupHandler{
		UseCase: useCase,
	}
}

// CreateStockGroup cria um novo grupo de estoque.
func (h *StockGroupHandler) CreateStockGroup(c *gin.Context) {
	var group models.StockGroup
	if err := c.ShouldBindJSON(&group); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.UseCase.CreateStockGroup(&group); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, group)
}

// GetAllStockGroups retorna todos os grupos de estoque.
func (h *StockGroupHandler) GetAllStockGroups(c *gin.Context) {
	groups, err := h.UseCase.GetAllStockGroups()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, groups)
}

// GetStockGroupByID retorna um grupo de estoque pelo ID.
func (h *StockGroupHandler) GetStockGroupByID(c *gin.Context) {
	idParam := c.Param("id")
	identifier, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	group, err := h.UseCase.GetStockGroupByIdentifier(string(identifier))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Grupo de estoque não encontrado"})
		return
	}

	c.JSON(http.StatusOK, group)
}

// UpdateStockGroup atualiza os dados de um grupo de estoque.
func (h *StockGroupHandler) UpdateStockGroup(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var group models.StockGroup
	if err := c.ShouldBindJSON(&group); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Certifique-se de não sobrescrever os campos de data
	// ou remova-os da estrutura antes de atualizar se forem zero.
	// Uma opção é buscar o registro atual e manter os valores existentes:
	existing, err := h.UseCase.GetStockGroupByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Grupo de estoque não encontrado"})
		return
	}
	group.ID = existing.ID
	group.CreatedAt = existing.CreatedAt // mantém a data original
	group.UpdatedAt = existing.UpdatedAt // o banco atualizará esse valor automaticamente

	if err := h.UseCase.UpdateStockGroup(&group); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, group)
}

// DeleteStockGroup remove um grupo de estoque.
func (h *StockGroupHandler) DeleteStockGroup(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	if err := h.UseCase.DeleteStockGroup(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Grupo de estoque deletado com sucesso"})
}

func (h *StockGroupHandler) GetCriticalStockGroups(c *gin.Context) {
	groups, err := h.UseCase.GetCriticalStockGroups()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, groups)
}
