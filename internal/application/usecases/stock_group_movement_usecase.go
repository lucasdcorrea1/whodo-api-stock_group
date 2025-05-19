package usecases

import (
	"fmt"

	"gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/domain/models"
	"gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/domain/repository"
	// "gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/infrastructure/repositories"
)

type StockMovementUseCase struct {
	MovementRepo   repository.StockMovementRepository
	StockGroupRepo repository.StockGroupRepository
}

func NewStockMovementUseCase(movementRepo repository.StockMovementRepository, groupRepo repository.StockGroupRepository) *StockMovementUseCase {
	return &StockMovementUseCase{
		MovementRepo:   movementRepo,
		StockGroupRepo: groupRepo,
	}
}

func (uc *StockMovementUseCase) CreateMovement(movement *models.StockMovement, event string) error {
	if err := uc.MovementRepo.Create(movement); err != nil {
		return fmt.Errorf("failed to create stock movement: %w", err)
	}

	group, err := uc.StockGroupRepo.FindById(movement.StockGroupID)
	if err != nil {
		return fmt.Errorf("failed to find stock group: %w", err)
	}

	if event != "order_sync" {
		newStockValue := group.StockValue + movement.QuantityIn - movement.QuantityOut
		group.StockValue = newStockValue
	}

	if err := uc.StockGroupRepo.Update(group); err != nil {
		return fmt.Errorf("failed to update stock group: %w", err)
	}

	return nil
}

// GetMovementsByGroup retorna todos os movimentos para um dado stock_group_id.
func (uc *StockMovementUseCase) GetMovementsByGroup(stockGroupID uint) ([]models.StockMovement, error) {
	return uc.MovementRepo.FindByStockGroup(stockGroupID)
}

// GetStockMovements retorna os movimentos filtrados.
func (uc *StockMovementUseCase) GetStockMovements(stockGroupID uint, origin, movementType string, limit, offset int) ([]models.StockMovement, int, error) {
	return uc.MovementRepo.SearchStockMovements(stockGroupID, origin, movementType, limit, offset)
}
