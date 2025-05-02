package models

import "time"

// StockGroup representa o grupo de estoque que categoriza os produtos.
type StockGroup struct {
	ID           uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	Name         string    `json:"name"`
	Identifier   string    `json:"identifier"`
	Category     string    `json:"category"`
	Color        string    `json:"color"`
	Size         string    `json:"size"`
	StockValue   float64   `json:"stock_value"`
	MinimumStock uint      `json:"minimum_stock" gorm:"column:minimum_stock;not null;default:0"`
	CreatedAt    time.Time `json:"created_at" gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt    time.Time `json:"updated_at" gorm:"default:CURRENT_TIMESTAMP"`
}
