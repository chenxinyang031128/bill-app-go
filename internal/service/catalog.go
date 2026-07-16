package service

import (
	"bill-app-go/internal/database"
	"bill-app-go/internal/model"
)

func ListCatalog(projectID int64) ([]model.Catalog, error) {
	var items []model.Catalog
	q := database.DB.Order("id ASC")
	if projectID > 0 {
		q = q.Where("project_id = ? OR project_id = 0", projectID)
	}
	err := q.Find(&items).Error
	return items, err
}

func GetCatalog(id int64) (*model.Catalog, error) {
	var c model.Catalog
	err := database.DB.First(&c, id).Error
	return &c, err
}

func CreateCatalog(c *model.Catalog) error {
	return database.DB.Create(c).Error
}

func UpdateCatalog(id int64, c *model.Catalog) error {
	var existing model.Catalog
	if err := database.DB.First(&existing, id).Error; err != nil {
		return err
	}
	existing.ProjectID = c.ProjectID
	existing.Category = c.Category
	existing.Content = c.Content
	existing.Unit = c.Unit
	existing.Price = c.Price
	existing.CPU = c.CPU
	existing.Mem = c.Mem
	existing.Remark = c.Remark
	existing.StorageType = c.StorageType
	existing.StorageSize = c.StorageSize
	return database.DB.Save(&existing).Error
}

func DeleteCatalog(id int64) error {
	return database.DB.Delete(&model.Catalog{}, id).Error
}
