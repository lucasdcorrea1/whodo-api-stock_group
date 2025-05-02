package usecases

import (
	"GoModuleStockGroup/internal/domain/models"
	"GoModuleStockGroup/internal/domain/repository"
)

type StockGroupUseCase struct {
	Repo repository.StockGroupRepository
}

func NewStockGroupUseCase(repo repository.StockGroupRepository) *StockGroupUseCase {
	return &StockGroupUseCase{
		Repo: repo,
	}
}

func (uc *StockGroupUseCase) CreateStockGroup(group *models.StockGroup) error {
	return uc.Repo.Create(group)
}

func (uc *StockGroupUseCase) GetAllStockGroups() ([]models.StockGroup, error) {
	return uc.Repo.FindAll()
}

func (uc *StockGroupUseCase) GetStockGroupByID(id uint) (*models.StockGroup, error) {
	return uc.Repo.FindById(id)
}

func (uc *StockGroupUseCase) GetStockGroupByIdentifier(identifier string) (*models.StockGroup, error) {
	return uc.Repo.FindByIdentifier(identifier)
}

func (uc *StockGroupUseCase) UpdateStockGroup(group *models.StockGroup) error {
	return uc.Repo.Update(group)
}

func (uc *StockGroupUseCase) DeleteStockGroup(id uint) error {
	return uc.Repo.Delete(id)
}

func (uc *StockGroupUseCase) GetCriticalStockGroups() ([]models.StockGroup, error) {
	return uc.Repo.FindCriticalStockGroups()
}
