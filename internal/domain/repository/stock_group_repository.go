package repository

import (
	"gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/domain/models"
)

// StockGroupRepository define os métodos para acesso aos grupos de estoque.
type StockGroupRepository interface {
	Create(group *models.StockGroup) error
	FindAll() ([]models.StockGroup, error)
	FindCriticalStockGroups() ([]models.StockGroup, error)
	FindById(id uint) (*models.StockGroup, error)
	FindByIdentifier(identifier string) (*models.StockGroup, error)
	FindByAttributes(category, color, size string) (*models.StockGroup, error)
	Update(group *models.StockGroup) error
	Delete(id uint) error
}
