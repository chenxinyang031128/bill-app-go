package service

import (
	"bill-app-go/internal/database"
	"bill-app-go/internal/model"
	"fmt"

	"gorm.io/gorm"
)

// ListBills returns bills filtered by projectId, status, year.
func ListBills(projectID int64, status string, year int) ([]model.Bill, error) {
	var items []model.Bill
	q := database.DB.Order("id ASC")
	if projectID > 0 {
		q = q.Where("project_id = ?", projectID)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if year > 0 {
		q = q.Where("year = ?", year)
	}
	err := q.Find(&items).Error
	return items, err
}

// GetBill returns a single bill with its items and services.
func GetBill(id int64) (*model.Bill, error) {
	var bill model.Bill
	if err := database.DB.
		Preload("Items").
		Preload("Items.Services").
		First(&bill, id).Error; err != nil {
		return nil, err
	}
	return &bill, nil
}

// GenerateBill creates a bill from usage data for a given project/year/month.
func GenerateBill(projectID int64, year, month int) (*model.Bill, error) {
	// Check if bill already exists
	var existing model.Bill
	if err := database.DB.Where("project_id = ? AND year = ? AND month = ?", projectID, year, month).First(&existing).Error; err == nil {
		return nil, fmt.Errorf("账单已存在")
	}

	// Load project
	var project model.Project
	if err := database.DB.Preload("SubProjects").First(&project, projectID).Error; err != nil {
		return nil, fmt.Errorf("项目不存在")
	}

	// Load usages for this project/year/month
	var usages []model.Usage
	database.DB.Where("project_id = ? AND year = ? AND month = ?", projectID, year, month).Find(&usages)

	if len(usages) == 0 {
		return nil, fmt.Errorf("无资源用量")
	}

	// Load catalogs
	var catalogs []model.Catalog
	database.DB.Where("project_id = ? OR project_id = 0", projectID).Find(&catalogs)
	catMap := map[int64]model.Catalog{}
	for _, c := range catalogs {
		catMap[c.ID] = c
	}

	// Group usages by sub-project
	type spGroup struct {
		sp       model.SubProject
		services []model.BillService
		subTotal float64
	}
	spMap := map[int64]*spGroup{}
	spOrder := []int64{}

	for _, u := range usages {
		cat, ok := catMap[u.ServiceID]
		if !ok {
			continue
		}
		group, exists := spMap[u.SubProjectID]
		if !exists {
			var sp model.SubProject
			database.DB.First(&sp, u.SubProjectID)
			group = &spGroup{sp: sp}
			spMap[u.SubProjectID] = group
			spOrder = append(spOrder, u.SubProjectID)
		}
		amount := float64(u.Quantity) * cat.Price
		group.services = append(group.services, model.BillService{
			Name:   cat.Content,
			Unit:   cat.Unit,
			Price:  cat.Price,
			Qty:    u.Quantity,
			Amount: amount,
		})
		group.subTotal += amount
	}

	// Create bill
	billName := fmt.Sprintf("%s %d年%d月账单", project.Name, year, month)
	total := 0.0
	for _, g := range spMap {
		total += g.subTotal
	}

	bill := model.Bill{
		Name:      billName,
		ProjectID: projectID,
		Year:      year,
		Month:     month,
		SubCount:  len(spMap),
		Total:     total,
		Status:    "pending",
	}
	if err := database.DB.Create(&bill).Error; err != nil {
		return nil, err
	}

	// Create bill items and services
	for _, spID := range spOrder {
		group := spMap[spID]
		item := model.BillItem{
			BillID:         bill.ID,
			SubProjectID:   spID,
			SubProjectName: group.sp.Name,
			Dept:           group.sp.Dept,
			SubTotal:       group.subTotal,
		}
		database.DB.Create(&item)

		for i := range group.services {
			group.services[i].BillItemID = item.ID
			database.DB.Create(&group.services[i])
		}
	}

	// Reload with associations
	return GetBill(bill.ID)
}

// BatchGenerateResult holds the result of batch generation.
type BatchGenerateResult struct {
	Generated int `json:"generated"`
	Skipped    int `json:"skipped"`
}

// BatchGenerateBills generates bills for a range of months.
func BatchGenerateBills(projectID int64, startYear, startMonth, endYear, endMonth int) (*BatchGenerateResult, error) {
	result := &BatchGenerateResult{}
	y, m := startYear, startMonth
	for {
		if y > endYear || (y == endYear && m > endMonth) {
			break
		}
		_, err := GenerateBill(projectID, y, m)
		if err != nil {
			result.Skipped++
		} else {
			result.Generated++
		}
		m++
		if m > 12 {
			m = 1
			y++
		}
	}
	return result, nil
}

// UpdateBill updates a bill's basic fields.
func UpdateBill(id int64, b *model.Bill) error {
	var existing model.Bill
	if err := database.DB.First(&existing, id).Error; err != nil {
		return err
	}
	existing.Name = b.Name
	existing.ProjectID = b.ProjectID
	existing.Year = b.Year
	existing.Month = b.Month
	existing.Total = b.Total
	existing.SubCount = b.SubCount
	return database.DB.Save(&existing).Error
}

// DeleteBill deletes a bill and its items/services.
func DeleteBill(id int64) error {
	return database.DB.Transaction(func(tx *gorm.DB) error {
		// Delete services first
		if err := tx.Exec(
			"DELETE FROM bill_services WHERE bill_item_id IN (SELECT id FROM bill_items WHERE bill_id = ?)", id,
		).Error; err != nil {
			return err
		}
		// Delete items
		if err := tx.Where("bill_id = ?", id).Delete(&model.BillItem{}).Error; err != nil {
			return err
		}
		// Delete bill
		return tx.Delete(&model.Bill{}, id).Error
	})
}

// SetBillStatus updates bill status and reject reason.
func SetBillStatus(id int64, status, rejectReason string) error {
	return database.DB.Model(&model.Bill{}).Where("id = ?", id).
		Updates(map[string]any{"status": status, "reject_reason": rejectReason}).Error
}
