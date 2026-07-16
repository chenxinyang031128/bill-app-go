package service

import (
	"bill-app-go/internal/database"
	"bill-app-go/internal/model"

	"gorm.io/gorm"
)

func ListProjects() ([]model.Project, error) {
	var projects []model.Project
	err := database.DB.Preload("SubProjects").Find(&projects).Error
	return projects, err
}

func GetProject(id int64) (*model.Project, error) {
	var p model.Project
	err := database.DB.Preload("SubProjects").First(&p, id).Error
	return &p, err
}

func CreateProject(name string) (*model.Project, error) {
	p := model.Project{Name: name}
	err := database.DB.Create(&p).Error
	return &p, err
}

func UpdateProject(id int64, name string) (*model.Project, error) {
	var p model.Project
	if err := database.DB.First(&p, id).Error; err != nil {
		return nil, err
	}
	p.Name = name
	err := database.DB.Save(&p).Error
	return &p, err
}

func DeleteProject(id int64) error {
	return database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("project_id = ?", id).Delete(&model.SubProject{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Project{}, id).Error
	})
}

func CreateSubProject(projectID int64, name, dept string, budget float64) (*model.SubProject, error) {
	sp := model.SubProject{ProjectID: projectID, Name: name, Dept: dept, Budget: budget}
	err := database.DB.Create(&sp).Error
	return &sp, err
}

func UpdateSubProject(id int64, name, dept string, budget float64) (*model.SubProject, error) {
	var sp model.SubProject
	if err := database.DB.First(&sp, id).Error; err != nil {
		return nil, err
	}
	sp.Name = name
	sp.Dept = dept
	sp.Budget = budget
	err := database.DB.Save(&sp).Error
	return &sp, err
}

func DeleteSubProject(id int64) error {
	return database.DB.Delete(&model.SubProject{}, id).Error
}
