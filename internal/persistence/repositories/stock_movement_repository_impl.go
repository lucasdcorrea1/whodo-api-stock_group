package repositories

import (
	"gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/domain/models"
	"gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/domain/repository"
	"gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/persistence/database"
)

type StockMovementRepositoryImpl struct{}

func NewStockMovementRepository() repository.StockMovementRepository {
	return &StockMovementRepositoryImpl{}
}

func (r *StockMovementRepositoryImpl) Create(movement *models.StockMovement) error {
	db := database.GetDB()
	return db.Create(movement).Error
}

// Retorna os movimentos de um grupo específico, pré-carregando os dados do grupo.
func (r *StockMovementRepositoryImpl) FindByStockGroup(stockGroupID uint) ([]models.StockMovement, error) {
	db := database.GetDB()
	var movements []models.StockMovement
	err := db.
		Preload("StockGroup").
		Where("stock_group_id = ?", stockGroupID).
		Order("movement_date desc").
		Find(&movements).Error
	return movements, err
}

// Pesquisa os movimentos com filtros dinâmicos e pré-carrega os dados do grupo.
func (r *StockMovementRepositoryImpl) SearchStockMovements(stockGroupID uint, origin, movementType string, limit, offset int) ([]models.StockMovement, int, error) {
	db := database.GetDB()
	var movements []models.StockMovement
	var totalCount int64

	query := db.Model(&models.StockMovement{})

	if stockGroupID != 0 {
		query = query.Where("stock_group_id = ?", stockGroupID)
	}
	if origin != "" {
		query = query.Where("origin = ?", origin)
	}
	// Se movementType for "entrada", filtrar por quantity_in > 0;
	// se "saida", por quantity_out > 0.
	if movementType == "entrada" {
		query = query.Where("quantity_in > 0")
	} else if movementType == "saida" {
		query = query.Where("quantity_out > 0")
	}

	// Conta o total
	if err := query.Count(&totalCount).Error; err != nil {
		return nil, 0, err
	}

	// Pré-carrega o relacionamento com StockGroup para obter categoria, tamanho e cor.
	if err := query.
		Preload("StockGroup").
		Order("movement_date desc").
		Limit(limit).
		Offset(offset).
		Find(&movements).Error; err != nil {
		return nil, 0, err
	}

	return movements, int(totalCount), nil
}
