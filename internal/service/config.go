package service

import (
	"bill-app-go/internal/database"
	"bill-app-go/internal/model"
)

func ListConfigs(projectID int64) ([]model.Config, error) {
	var items []model.Config
	q := database.DB.Order("id ASC")
	if projectID > 0 {
		q = q.Where("project_id = ? OR project_id = 0", projectID)
	}
	err := q.Find(&items).Error
	return items, err
}

func CreateConfig(c *model.Config) error {
	return database.DB.Create(c).Error
}

func UpdateConfig(id int64, c *model.Config) error {
	var existing model.Config
	if err := database.DB.First(&existing, id).Error; err != nil {
		return err
	}
	existing.ProjectID = c.ProjectID
	existing.Cycle = c.Cycle
	existing.BillingScope = c.BillingScope
	existing.StartDate = c.StartDate
	existing.EndDate = c.EndDate
	existing.Budget = c.Budget
	existing.AutoGenerate = c.AutoGenerate
	return database.DB.Save(&existing).Error
}

func DeleteConfig(id int64) error {
	return database.DB.Delete(&model.Config{}, id).Error
}
