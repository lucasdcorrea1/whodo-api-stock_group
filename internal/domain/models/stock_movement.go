package models

import "time"

type StockMovement struct {
	ID            int64     `json:"id" gorm:"primaryKey"`
	StockGroupID  uint      `json:"stock_group_id"`
	MovementDate  time.Time `json:"movement_date" gorm:"default:CURRENT_TIMESTAMP"`
	QuantityIn    float64   `json:"quantity_in" gorm:"default:0"`
	QuantityOut   float64   `json:"quantity_out" gorm:"default:0"`
	Justification string    `json:"justification"`
	Origin        string    `json:"origin"` // Ex: "shopify", "internal", "production"
	CreatedAt     time.Time `json:"created_at" gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt     time.Time `json:"updated_at" gorm:"default:CURRENT_TIMESTAMP;autoUpdateTime"`
	OrderID       *int64    `json:"order_id"`

	StockGroup  StockGroup `gorm:"foreignKey:StockGroupID"`
	AlteredById *string    `json:"altered_by_id"`
	AlteredBy   *string    `json:"altered_by"`
}
