package model

import "time"

type SubProject struct {
	ID        int64    `json:"id" gorm:"primaryKey;autoIncrement"`
	ProjectID int64    `json:"projectId" gorm:"not null;index"`
	Name      string   `json:"name" gorm:"not null"`
	Dept      string   `json:"dept"`
	Budget    float64  `json:"budget" gorm:"default:0"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (SubProject) TableName() string { return "sub_projects" }
