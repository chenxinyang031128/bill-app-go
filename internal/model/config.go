package model

import "time"

type Config struct {
	ID           int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	ProjectID    int64     `json:"projectId" gorm:"index"`
	Cycle        string    `json:"cycle" gorm:"default:'monthly'"`           // monthly / quarterly / yearly
	BillingScope string    `json:"billingScope" gorm:"default:'subproject'"` // subproject / project
	StartDate    string    `json:"startDate"`
	EndDate      string    `json:"endDate"`
	Budget       float64   `json:"budget" gorm:"default:0"`
	AutoGenerate bool      `json:"autoGenerate" gorm:"default:false"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

func (Config) TableName() string { return "configs" }
