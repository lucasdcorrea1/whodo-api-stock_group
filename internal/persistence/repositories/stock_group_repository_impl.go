package repositories

import (
	"gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/domain/models"
	"gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/domain/repository"
	"gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/persistence/database"

	"gorm.io/gorm"
)

type StockGroupRepositoryImpl struct {
	DB *gorm.DB
}

func NewStockGroupRepository() repository.StockGroupRepository {
	return &StockGroupRepositoryImpl{}
}

func (r *StockGroupRepositoryImpl) Create(group *models.StockGroup) error {
	db := database.GetDB().Debug() // Ative o debug para ver a query
	return db.Select("name", "identifier", "category", "color", "size", "stock_value", "minimum_stock").Create(group).Error
}

func (r *StockGroupRepositoryImpl) FindAll() ([]models.StockGroup, error) {
	db := database.GetDB()
	var groups []models.StockGroup
	err := db.Find(&groups).Error
	return groups, err
}

func (r *StockGroupRepositoryImpl) FindById(id uint) (*models.StockGroup, error) {
	db := database.GetDB()
	var group models.StockGroup
	if err := db.First(&group, id).Error; err != nil {
		return nil, err
	}
	return &group, nil
}

func (r *StockGroupRepositoryImpl) FindByIdentifier(identifier string) (*models.StockGroup, error) {
	db := database.GetDB()
	var group models.StockGroup
	if err := db.Where("identifier = ?", identifier).First(&group).Error; err != nil {
		return nil, err
	}
	return &group, nil
}

func (r *StockGroupRepositoryImpl) Update(group *models.StockGroup) error {
	db := database.GetDB()
	return db.Save(group).Error
}

func (r *StockGroupRepositoryImpl) Delete(id uint) error {
	db := database.GetDB()
	return db.Delete(&models.StockGroup{}, id).Error
}

func (r *StockGroupRepositoryImpl) FindByAttributes(category, color, size string) (*models.StockGroup, error) {
	db := database.GetDB()
	var group models.StockGroup
	if err := db.Where("category = ? AND color = ? AND size = ?", category, color, size).First(&group).Error; err != nil {
		return nil, err
	}
	return &group, nil
}

func (r *StockGroupRepositoryImpl) FindCriticalStockGroups() ([]models.StockGroup, error) {
	db := database.GetDB()
	var groups []models.StockGroup
	err := db.
		Where("stock_value < minimum_stock"). // Filtra grupos com estoque abaixo do mínimo
		Find(&groups).Error
	return groups, err
}

// func (repo *StockGroupRepositoryImpl) UpsertProducts(products []models.Product) error {
// 	return repo.DB.Clauses(clause.OnConflict{UpdateAll: true}).CreateInBatches(products, len(products)).Error
// }
