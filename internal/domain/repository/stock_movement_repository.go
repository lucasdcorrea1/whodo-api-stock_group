package repository

import "gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/domain/models"

type StockMovementRepository interface {
	Create(movement *models.StockMovement) error
	FindByStockGroup(stockGroupID uint) ([]models.StockMovement, error)
	SearchStockMovements(stockGroupID uint, origin, movementType string, limit, offset int) ([]models.StockMovement, int, error)
}
