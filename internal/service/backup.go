package service

import (
	"encoding/json"
	"os"

	"bill-app-go/internal/database"
	"bill-app-go/internal/model"

	"gorm.io/gorm"
)

type BackupData struct {
	Projects     []model.Project     `json:"projects"`
	SubProjects  []model.SubProject  `json:"subProjects"`
	Catalogs     []model.Catalog     `json:"catalogs"`
	Usages       []model.Usage       `json:"usages"`
	Bills        []model.Bill        `json:"bills"`
	BillItems    []model.BillItem     `json:"billItems"`
	BillServices []model.BillService `json:"billServices"`
	Configs      []model.Config      `json:"configs"`
}

func ExportBackup() ([]byte, error) {
	var data BackupData
	database.DB.Preload("SubProjects").Find(&data.Projects)
	database.DB.Find(&data.SubProjects)
	database.DB.Find(&data.Catalogs)
	database.DB.Find(&data.Usages)
	database.DB.Find(&data.Bills)
	database.DB.Find(&data.BillItems)
	database.DB.Find(&data.BillServices)
	database.DB.Find(&data.Configs)
	return json.MarshalIndent(data, "", "  ")
}

func ImportBackup(data BackupData) (int, error) {
	count := 0
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		tx.Exec("SET FOREIGN_KEY_CHECKS = 0")
		tx.Exec("TRUNCATE TABLE bill_services")
		tx.Exec("TRUNCATE TABLE bill_items")
		tx.Exec("TRUNCATE TABLE configs")
		tx.Exec("TRUNCATE TABLE bills")
		tx.Exec("TRUNCATE TABLE usages")
		tx.Exec("TRUNCATE TABLE catalogs")
		tx.Exec("TRUNCATE TABLE sub_projects")
		tx.Exec("TRUNCATE TABLE projects")
		tx.Exec("SET FOREIGN_KEY_CHECKS = 1")
		for _, p := range data.Projects {
			if e := tx.Omit("SubProjects").Create(&p).Error; e != nil {
				return e
			}
			count++
		}
		for _, sp := range data.SubProjects {
			if e := tx.Create(&sp).Error; e != nil {
				return e
			}
			count++
		}
		for _, c := range data.Catalogs {
			if e := tx.Create(&c).Error; e != nil {
				return e
			}
			count++
		}
		for _, u := range data.Usages {
			if e := tx.Create(&u).Error; e != nil {
				return e
			}
			count++
		}
		for _, b := range data.Bills {
			if e := tx.Omit("Items").Create(&b).Error; e != nil {
				return e
			}
			count++
		}
		for _, bi := range data.BillItems {
			if e := tx.Omit("Services").Create(&bi).Error; e != nil {
				return e
			}
			count++
		}
		for _, bs := range data.BillServices {
			if e := tx.Create(&bs).Error; e != nil {
				return e
			}
			count++
		}
		for _, c := range data.Configs {
			if e := tx.Create(&c).Error; e != nil {
				return e
			}
			count++
		}
		return nil
	})
	return count, err
}

func ResetAll() error {
	return database.DB.Transaction(func(tx *gorm.DB) error {
		tx.Exec("SET FOREIGN_KEY_CHECKS = 0")
		e := tx.Exec("TRUNCATE TABLE bill_services").Error
		if e != nil {
			return e
		}
		e = tx.Exec("TRUNCATE TABLE bill_items").Error
		if e != nil {
			return e
		}
		e = tx.Exec("TRUNCATE TABLE configs").Error
		if e != nil {
			return e
		}
		e = tx.Exec("TRUNCATE TABLE bills").Error
		if e != nil {
			return e
		}
		e = tx.Exec("TRUNCATE TABLE usages").Error
		if e != nil {
			return e
		}
		e = tx.Exec("TRUNCATE TABLE catalogs").Error
		if e != nil {
			return e
		}
		e = tx.Exec("TRUNCATE TABLE sub_projects").Error
		if e != nil {
			return e
		}
		e = tx.Exec("TRUNCATE TABLE projects").Error
		if e != nil {
			return e
		}
		tx.Exec("SET FOREIGN_KEY_CHECKS = 1")
		return nil
	})
}

func SaveTempFile(data []byte, prefix string) (string, error) {
	f, err := os.CreateTemp("", prefix+"-*.json")
	if err != nil {
		return "", err
	}
	defer f.Close()
	_, err = f.Write(data)
	return f.Name(), err
}
