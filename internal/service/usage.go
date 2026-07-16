package service

import (
	"bill-app-go/internal/database"
	"bill-app-go/internal/model"
)

func ListUsage(projectID int64, year, month int) ([]model.Usage, error) {
	var items []model.Usage
	q := database.DB.Order("id ASC")
	if projectID > 0 {
		q = q.Where("project_id = ?", projectID)
	}
	if year > 0 {
		q = q.Where("year = ?", year)
	}
	if month > 0 {
		q = q.Where("month = ?", month)
	}
	err := q.Find(&items).Error
	return items, err
}

func CreateUsage(u *model.Usage) error {
	return database.DB.Create(u).Error
}

func UpdateUsage(id int64, u *model.Usage) error {
	var existing model.Usage
	if err := database.DB.First(&existing, id).Error; err != nil {
		return err
	}
	existing.ProjectID = u.ProjectID
	existing.SubProjectID = u.SubProjectID
	existing.ServiceID = u.ServiceID
	existing.Year = u.Year
	existing.Month = u.Month
	existing.Quantity = u.Quantity
	return database.DB.Save(&existing).Error
}

func DeleteUsage(id int64) error {
	return database.DB.Delete(&model.Usage{}, id).Error
}
