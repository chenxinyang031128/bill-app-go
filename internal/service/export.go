package service

import (
	"fmt"

	"bill-app-go/internal/database"
	"bill-app-go/internal/model"

	"github.com/xuri/excelize/v2"
)

// ExportProjectXlsx generates an xlsx with sub-projects × months × usage × fees.
func ExportProjectXlsx(projectID int64) (*excelize.File, error) {
	var project model.Project
	if err := database.DB.Preload("SubProjects").First(&project, projectID).Error; err != nil {
		return nil, err
	}

	var usages []model.Usage
	database.DB.Where("project_id = ?", projectID).Find(&usages)

	var catalogs []model.Catalog
	database.DB.Where("project_id = ? OR project_id = 0", projectID).Find(&catalogs)
	catMap := map[int64]model.Catalog{}
	for _, c := range catalogs {
		catMap[c.ID] = c
	}

	f := excelize.NewFile()
	sheet := "账单明细"
	f.SetSheetName("Sheet1", sheet)

	headers := []string{"子项目", "部门", "月份", "服务内容", "分类", "单位", "单价", "数量", "金额"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
	}

	spMap := map[int64]model.SubProject{}
	for _, sp := range project.SubProjects {
		spMap[sp.ID] = sp
	}

	row := 2
	for _, u := range usages {
		sp := spMap[u.SubProjectID]
		cat := catMap[u.ServiceID]
		amount := float64(u.Quantity) * cat.Price
		cols := []any{
			sp.Name, sp.Dept,
			fmt.Sprintf("%d-%02d", u.Year, u.Month),
			cat.Content, cat.Category, cat.Unit,
			cat.Price, u.Quantity, amount,
		}
		for i, v := range cols {
			cell, _ := excelize.CoordinatesToCellName(i+1, row)
			f.SetCellValue(sheet, cell, v)
		}
		row++
	}

	return f, nil
}

// ExportCatalogXlsx generates xlsx of catalog items.
func ExportCatalogXlsx(projectID int64) (*excelize.File, error) {
	var items []model.Catalog
	q := database.DB.Order("id ASC")
	if projectID > 0 {
		q = q.Where("project_id = ? OR project_id = 0", projectID)
	}
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}

	f := excelize.NewFile()
	sheet := "服务目录"
	f.SetSheetName("Sheet1", sheet)

	headers := []string{"服务类别", "服务内容", "单位", "单价", "CPU", "内存", "备注"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
	}

	for i, c := range items {
		row := i + 2
		cols := []any{c.Category, c.Content, c.Unit, c.Price, c.CPU, c.Mem, c.Remark}
		for j, v := range cols {
			cell, _ := excelize.CoordinatesToCellName(j+1, row)
			f.SetCellValue(sheet, cell, v)
		}
	}

	return f, nil
}

// ExportBillXlsx generates xlsx for a specific bill with items and services.
func ExportBillXlsx(billID int64) (*excelize.File, error) {
	bill, err := GetBill(billID)
	if err != nil {
		return nil, err
	}

	f := excelize.NewFile()
	sheet := bill.Name
	f.SetSheetName("Sheet1", sheet)

	// Title row
	f.SetCellValue(sheet, "A1", bill.Name)
	f.SetCellValue(sheet, "A2", fmt.Sprintf("账单月份: %d年%d月", bill.Year, bill.Month))
	f.SetCellValue(sheet, "A3", fmt.Sprintf("总金额: ¥%.2f", bill.Total))

	// Headers
	startRow := 5
	headers := []string{"子项目", "使用单位", "服务内容", "单位", "单价", "数量", "金额"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, startRow)
		f.SetCellValue(sheet, cell, h)
	}

	row := startRow + 1
	for _, item := range bill.Items {
		for _, svc := range item.Services {
			cols := []any{item.SubProjectName, item.Dept, svc.Name, svc.Unit, svc.Price, svc.Qty, svc.Amount}
			for i, v := range cols {
				cell, _ := excelize.CoordinatesToCellName(i+1, row)
				f.SetCellValue(sheet, cell, v)
			}
			row++
		}
		// Subtotal row
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("小计: %s", item.SubProjectName))
		cell, _ := excelize.CoordinatesToCellName(7, row)
		f.SetCellValue(sheet, cell, item.SubTotal)
		row++
	}

	return f, nil
}
