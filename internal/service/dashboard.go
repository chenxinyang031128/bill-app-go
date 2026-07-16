package service

import (
	"bill-app-go/internal/database"
	"bill-app-go/internal/model"
	"fmt"
	"time"
)

// GetDashboardSummary returns the summary data for the dashboard.
func GetDashboardSummary() (*model.DashboardSummary, []model.AlertItem, []model.ProjectMonthCost, error) {
	now := time.Now()
	year := now.Year()
	month := int(now.Month())

	s := &model.DashboardSummary{
		CurrentYear:  year,
		CurrentMonth: month,
	}

	database.DB.Model(&model.Project{}).Count(&s.TotalProjects)
	database.DB.Model(&model.Bill{}).Where("status = ?", "pending").Count(&s.PendingReview)
	database.DB.Model(&model.Bill{}).Where("status = ?", "approved").
		Select("COALESCE(SUM(total),0)").Scan(&s.ApprovedRevenue)
	database.DB.Model(&model.Bill{}).Count(&s.TotalBills)

	// Build alerts from configs with budget
	var configs []model.Config
	database.DB.Where("budget > 0").Find(&configs)

	var alerts []model.AlertItem
	for _, cfg := range configs {
		var monthCost float64
		database.DB.Model(&model.Bill{}).
			Where("project_id = ? AND year = ? AND month = ? AND status = 'approved'", cfg.ProjectID, year, month).
			Select("COALESCE(SUM(total),0)").Scan(&monthCost)

		if cfg.Budget > 0 {
			ratio := monthCost / cfg.Budget
			var proj model.Project
			database.DB.First(&proj, cfg.ProjectID)
			if ratio >= 1 {
				alerts = append(alerts, model.AlertItem{
					Msg:   proj.Name + " 预算已超支",
					Ratio: ratio,
					Type:  "danger",
				})
			} else if ratio >= 0.8 {
				alerts = append(alerts, model.AlertItem{
					Msg:   proj.Name + " 预算使用率达" + formatPercent(ratio) + "%",
					Ratio: ratio,
					Type:  "warning",
				})
			}
		}
	}

	// Build project month costs
	var projects []model.Project
	database.DB.Preload("SubProjects").Find(&projects)

	var costs []model.ProjectMonthCost
	for _, p := range projects {
		var monthCost float64
		database.DB.Model(&model.Bill{}).
			Where("project_id = ? AND year = ? AND month = ?", p.ID, year, month).
			Select("COALESCE(SUM(total),0)").Scan(&monthCost)

		var budget float64
		var cfg model.Config
		if err := database.DB.Where("project_id = ?", p.ID).First(&cfg).Error; err == nil {
			budget = cfg.Budget
		}

		costs = append(costs, model.ProjectMonthCost{
			ProjectID: p.ID,
			Name:      p.Name,
			SubCount:  len(p.SubProjects),
			Cost:      monthCost,
			Budget:    budget,
		})
	}

	return s, alerts, costs, nil
}

func formatPercent(r float64) string {
	return fmt.Sprintf("%.0f%%", r*100)
}

// GetProjectAnalysis returns monthly analysis for a project.
func GetProjectAnalysis(projectID int64, year int) (*model.ProjectAnalysis, error) {
	a := &model.ProjectAnalysis{}

	// Monthly totals (12 months)
	a.MonthlyTotals = make([]float64, 12)
	var monthlyResults []struct {
		Month  int
		Amount float64
	}
	database.DB.Model(&model.Bill{}).
		Select("month, COALESCE(SUM(total),0) as amount").
		Where("project_id = ? AND year = ? AND status = 'approved'", projectID, year).
		Group("month").Find(&monthlyResults)
	for _, mr := range monthlyResults {
		if mr.Month >= 1 && mr.Month <= 12 {
			a.MonthlyTotals[mr.Month-1] = mr.Amount
		}
	}

	// Sub-project costs
	var subResults []struct {
		SubProjectID int64
		Amount       float64
	}
	database.DB.Model(&model.BillItem{}).
		Select("sub_project_id, COALESCE(SUM(sub_total),0) as amount").
		Where("bill_id IN (SELECT id FROM bills WHERE project_id = ? AND year = ? AND status = 'approved')", projectID, year).
		Group("sub_project_id").Order("amount DESC").
		Find(&subResults)

	for _, sr := range subResults {
		var sp model.SubProject
		database.DB.First(&sp, sr.SubProjectID)
		a.SubCosts = append(a.SubCosts, model.SubCostItem{
			Name: sp.Name,
			Cost: sr.Amount,
		})
	}

	// Bills for this project/year
	database.DB.Where("project_id = ? AND year = ?", projectID, year).
		Order("month ASC").Find(&a.Bills)

	return a, nil
}
