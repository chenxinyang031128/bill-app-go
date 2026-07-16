package model

import "time"

type Usage struct {
	ID           int64    `json:"id" gorm:"primaryKey;autoIncrement"`
	ProjectID     int64    `json:"projectId" gorm:"not null;index"`
	SubProjectID  int64    `json:"subProjectId" gorm:"not null;index"`
	ServiceID     int64    `json:"serviceId" gorm:"not null;index"`
	Year          int      `json:"year"`
	Month         int      `json:"month"`
	Quantity      int      `json:"quantity"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

func (Usage) TableName() string { return "usages" }
