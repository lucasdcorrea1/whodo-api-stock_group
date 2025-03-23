package repository

import "GoModuleStockGroup/internal/domain/models"

type StockMovementRepository interface {
	Create(movement *models.StockMovement) error
	FindByStockGroup(stockGroupID uint) ([]models.StockMovement, error)
	SearchStockMovements(stockGroupID uint, origin, movementType string, limit, offset int) ([]models.StockMovement, int, error)
}
