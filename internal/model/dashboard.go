package model

// Dashboard ????????????

type DashboardSummary struct {
	TotalProjects   int64   `json:"totalProjects"`
	PendingReview   int64   `json:"pendingReview"`
	ApprovedRevenue float64 `json:"approvedRevenue"`
	TotalBills      int64   `json:"totalBills"`
	CurrentYear     int     `json:"currentYear"`
	CurrentMonth    int     `json:"currentMonth"`
}

type AlertItem struct {
	Msg   string  `json:"msg"`
	Ratio float64 `json:"ratio"`
	Type  string  `json:"type"` // danger / warning
}

type ProjectMonthCost struct {
	ProjectID int64   `json:"projectId"`
	Name      string  `json:"name"`
	SubCount  int     `json:"subCount"`
	Cost      float64 `json:"cost"`
	Budget    float64 `json:"budget"`
}

type ProjectAnalysis struct {
	MonthlyTotals []float64     `json:"monthlyTotals"`
	SubCosts      []SubCostItem `json:"subCosts"`
	Bills         []Bill        `json:"bills"`
}

type SubCostItem struct {
	Name string  `json:"name"`
	Cost float64 `json:"cost"`
}
