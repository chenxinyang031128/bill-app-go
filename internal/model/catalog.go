package model

import "time"

type Catalog struct {
	ID        int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	ProjectID int64     `json:"projectId" gorm:"index"`
	Category  string    `json:"category"`
	Content   string    `json:"content" gorm:"not null"`
	Unit      string    `json:"unit"`
	Price     float64   `json:"price"`
	CPU       int       `json:"cpu"`
	Mem       int       `json:"mem"`
	Remark    string    `json:"remark"`
	// ???????????? util.js calcResources ???
	StorageType string `json:"storageType"`
	StorageSize int    `json:"storageSize"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

func (Catalog) TableName() string { return "catalogs" }
