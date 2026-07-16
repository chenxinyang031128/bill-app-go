package model

import "time"

type Project struct {
	ID        int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Name      string    `json:"name" gorm:"not null"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`

	SubProjects []SubProject `json:"subProjects" gorm:"foreignKey:ProjectID"`
}

func (Project) TableName() string { return "projects" }
