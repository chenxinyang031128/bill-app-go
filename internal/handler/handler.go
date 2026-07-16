package handler

import (
	"fmt"
	"net/http"
	"os"
	"strconv"

	"bill-app-go/internal/database"
	"bill-app-go/internal/model"
	"bill-app-go/internal/service"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api")
	{
		// ??? Projects ???
		api.GET("/projects", listProjects)
		api.GET("/projects/:id", getProject)
		api.POST("/projects", createProject)
		api.PUT("/projects/:id", updateProject)
		api.DELETE("/projects/:id", deleteProject)
		api.GET("/projects/:id/export", exportProjectXlsx)
		api.GET("/projects/:id/analysis", projectAnalysis)

		// ??? Sub-projects ???
		api.POST("/projects/:id/sub-projects", createSubProject)
		api.PUT("/sub-projects/:sid", updateSubProject)
		api.DELETE("/sub-projects/:sid", deleteSubProject)

		// ??? Catalog ???
		api.GET("/catalog", listCatalog)
		api.POST("/catalog", createCatalog)
		api.PUT("/catalog/:id", updateCatalog)
		api.DELETE("/catalog/:id", deleteCatalog)
		api.GET("/catalog/export", exportCatalogXlsx)

		// ??? Usage ???
		api.GET("/usage", listUsage)
		api.POST("/usage", upsertUsage)
		api.PUT("/usage/:id", updateUsage)
		api.DELETE("/usage/:id", deleteUsage)

		// ??? Bills ???
		api.GET("/bills", listBills)
		api.POST("/bills/generate", generateBill)
		api.POST("/bills/batch-generate", batchGenerateBills)
		api.GET("/bills/:id", getBill)
		api.PUT("/bills/:id", updateBill)
		api.DELETE("/bills/:id", deleteBill)
		api.PUT("/bills/:id/status", setBillStatus)
		api.GET("/bills/:id/export", exportBillXlsx)

		// ??? Config ???
		api.GET("/configs", listConfigs)
		api.POST("/configs", createConfig)
		api.PUT("/configs/:id", updateConfig)
		api.DELETE("/configs/:id", deleteConfig)

		// ??? Dashboard ???
		api.GET("/dashboard/summary", getDashboardSummary)

		// ??? Import ???
		api.POST("/import/govcloud", importGovcloud)
		api.POST("/import/catalog", importCatalog)
		api.POST("/import/usage", importUsage)

		// ??? Backup ???
		api.GET("/backup/export", backupExport)
		api.POST("/backup/import", backupImport)
		api.POST("/backup/reset", backupReset)

		// ??? Health ???
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})
	}
}

// ??? Projects ???

func listProjects(c *gin.Context) {
	projects, err := service.ListProjects()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, projects)
}

func getProject(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	p, err := service.GetProject(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, p)
}

func createProject(c *gin.Context) {
	var body struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	p, err := service.CreateProject(body.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, p)
}

func updateProject(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var body struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	p, err := service.UpdateProject(id, body.Name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, p)
}

func deleteProject(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := service.DeleteProject(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func exportProjectXlsx(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	f, err := service.ExportProjectXlsx(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=project-"+c.Param("id")+".xlsx")
	f.Write(c.Writer)
}

func projectAnalysis(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	year, _ := strconv.Atoi(c.Query("year"))
	a, err := service.GetProjectAnalysis(id, year)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, a)
}

// ??? Sub-projects ???

func createSubProject(c *gin.Context) {
	pid, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var body struct {
		Name   string  `json:"name" binding:"required"`
		Dept   string  `json:"dept"`
		Budget float64 `json:"budget"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	sp, err := service.CreateSubProject(pid, body.Name, body.Dept, body.Budget)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, sp)
}

func updateSubProject(c *gin.Context) {
	sid, _ := strconv.ParseInt(c.Param("sid"), 10, 64)
	var body struct {
		Name   string  `json:"name" binding:"required"`
		Dept   string  `json:"dept"`
		Budget float64 `json:"budget"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	sp, err := service.UpdateSubProject(sid, body.Name, body.Dept, body.Budget)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, sp)
}

func deleteSubProject(c *gin.Context) {
	sid, _ := strconv.ParseInt(c.Param("sid"), 10, 64)
	if err := service.DeleteSubProject(sid); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

// ??? Catalog ???

func listCatalog(c *gin.Context) {
	pid, _ := strconv.ParseInt(c.Query("project_id"), 10, 64)
	items, err := service.ListCatalog(pid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

func createCatalog(c *gin.Context) {
	var cat model.Catalog
	if err := c.ShouldBindJSON(&cat); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := service.CreateCatalog(&cat); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, cat)
}

func updateCatalog(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var cat model.Catalog
	if err := c.ShouldBindJSON(&cat); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := service.UpdateCatalog(id, &cat); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, cat)
}

func deleteCatalog(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := service.DeleteCatalog(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func exportCatalogXlsx(c *gin.Context) {
	pid, _ := strconv.ParseInt(c.Query("project_id"), 10, 64)
	f, err := service.ExportCatalogXlsx(pid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=catalog.xlsx")
	f.Write(c.Writer)
}

// ??? Usage ???

func listUsage(c *gin.Context) {
	pid, _ := strconv.ParseInt(c.Query("project_id"), 10, 64)
	year, _ := strconv.Atoi(c.Query("year"))
	month, _ := strconv.Atoi(c.Query("month"))
	items, err := service.ListUsage(pid, year, month)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

func upsertUsage(c *gin.Context) {
	var u model.Usage
	if err := c.ShouldBindJSON(&u); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// Upsert logic: if exists, update quantity
	var existing model.Usage
	if err := database.DB.Where("project_id = ? AND sub_project_id = ? AND service_id = ? AND year = ? AND month = ?",
		u.ProjectID, u.SubProjectID, u.ServiceID, u.Year, u.Month).First(&existing).Error; err != nil {
		// Not found ? create
		if err := service.CreateUsage(&u); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, u)
		return
	}
	// Found ? update quantity
	existing.Quantity = u.Quantity
	if err := service.UpdateUsage(existing.ID, &existing); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, existing)
}

func updateUsage(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var body struct {
		Quantity int `json:"quantity"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	u := model.Usage{Quantity: body.Quantity}
	if err := service.UpdateUsage(id, &u); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, u)
}

func deleteUsage(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := service.DeleteUsage(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

// ??? Bills ???

func listBills(c *gin.Context) {
	pid, _ := strconv.ParseInt(c.Query("project_id"), 10, 64)
	status := c.Query("status")
	year, _ := strconv.Atoi(c.Query("year"))
	items, err := service.ListBills(pid, status, year)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

func generateBill(c *gin.Context) {
	var body struct {
		ProjectID int64 `json:"projectId" binding:"required"`
		Year      int   `json:"year" binding:"required"`
		Month     int   `json:"month" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	bill, err := service.GenerateBill(body.ProjectID, body.Year, body.Month)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, bill)
}

func batchGenerateBills(c *gin.Context) {
	var body struct {
		ProjectID   int64 `json:"projectId" binding:"required"`
		StartYear   int   `json:"startYear" binding:"required"`
		StartMonth  int   `json:"startMonth" binding:"required"`
		EndYear     int   `json:"endYear" binding:"required"`
		EndMonth    int   `json:"endMonth" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := service.BatchGenerateBills(body.ProjectID, body.StartYear, body.StartMonth, body.EndYear, body.EndMonth)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func getBill(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	bill, err := service.GetBill(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, bill)
}

func updateBill(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var b model.Bill
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := service.UpdateBill(id, &b); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, b)
}

func deleteBill(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := service.DeleteBill(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func setBillStatus(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var body struct {
		Status       string `json:"status" binding:"required"`
		RejectReason string `json:"rejectReason"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := service.SetBillStatus(id, body.Status, body.RejectReason); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": id, "status": body.Status})
}

func exportBillXlsx(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	f, err := service.ExportBillXlsx(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=bill-"+c.Param("id")+".xlsx")
	f.Write(c.Writer)
}

// ??? Config ???

func listConfigs(c *gin.Context) {
	pid, _ := strconv.ParseInt(c.Query("project_id"), 10, 64)
	items, err := service.ListConfigs(pid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

func createConfig(c *gin.Context) {
	var cfg model.Config
	if err := c.ShouldBindJSON(&cfg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := service.CreateConfig(&cfg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, cfg)
}

func updateConfig(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var cfg model.Config
	if err := c.ShouldBindJSON(&cfg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := service.UpdateConfig(id, &cfg); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, cfg)
}

func deleteConfig(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := service.DeleteConfig(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

// ??? Dashboard ???

func getDashboardSummary(c *gin.Context) {
	s, alerts, costs, err := service.GetDashboardSummary()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// Flatten: frontend reads s.totalProjects, s.pendingReview, etc. directly
	resp := gin.H{
		"totalProjects":    s.TotalProjects,
		"pendingReview":    s.PendingReview,
		"approvedRevenue":  s.ApprovedRevenue,
		"totalBills":       s.TotalBills,
		"currentYear":      s.CurrentYear,
		"currentMonth":     s.CurrentMonth,
		"alerts":           alerts,
		"projectMonthCosts": costs,
	}
	c.JSON(http.StatusOK, resp)
}

// ??? Import ???

func importGovcloud(c *gin.Context) {
	// Parse form fields
	var projectID int64
	var newProjectName string

	if pidStr := c.PostForm("project_id"); pidStr != "" {
		projectID, _ = strconv.ParseInt(pidStr, 10, 64)
	}
	newProjectName = c.PostForm("new_project_name")

	year, _ := strconv.Atoi(c.PostForm("year"))
	month, _ := strconv.Atoi(c.PostForm("month"))

	// Save uploaded files to temp paths
	var pricePath, resourcePath, manualPath, mappingPath string

	if file, err := c.FormFile("priceFile"); err == nil {
		pricePath = "/tmp/gc-price-" + file.Filename
		c.SaveUploadedFile(file, pricePath)
		defer os.Remove(pricePath)
		// Debug: check file magic bytes
		if f, err := os.Open(pricePath); err == nil {
			buf := make([]byte, 8)
			n, _ := f.Read(buf)
			fi, _ := f.Stat()
			fmt.Printf("debug: priceFile name=%s size=%d firstBytes=%v\n", file.Filename, fi.Size(), buf[:n])
			f.Close()
		}
	}
	if file, err := c.FormFile("resourceFile"); err == nil {
		resourcePath = "/tmp/gc-resource-" + file.Filename
		c.SaveUploadedFile(file, resourcePath)
		defer os.Remove(resourcePath)
		if f, err := os.Open(resourcePath); err == nil {
			buf := make([]byte, 8)
			n, _ := f.Read(buf)
			fi, _ := f.Stat()
			fmt.Printf("debug: resourceFile name=%s size=%d firstBytes=%v\n", file.Filename, fi.Size(), buf[:n])
			f.Close()
		}
	}
	if file, err := c.FormFile("manualFile"); err == nil {
		manualPath = "/tmp/gc-manual-" + file.Filename
		c.SaveUploadedFile(file, manualPath)
		defer os.Remove(manualPath)
	}
	if file, err := c.FormFile("mappingFile"); err == nil {
		mappingPath = "/tmp/gc-mapping-" + file.Filename
		c.SaveUploadedFile(file, mappingPath)
		defer os.Remove(mappingPath)
	}

	result, err := service.ImportGovcloudExcel(projectID, newProjectName, year, month,
		pricePath, resourcePath, manualPath, mappingPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func importCatalog(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file required"})
		return
	}
	pid, _ := strconv.ParseInt(c.PostForm("project_id"), 10, 64)

	tmpPath := "/tmp/cat-import-" + file.Filename
	if err := c.SaveUploadedFile(file, tmpPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer os.Remove(tmpPath)

	result, err := service.ImportCatalogExcel(pid, tmpPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func importUsage(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file required"})
		return
	}
	pid, _ := strconv.ParseInt(c.PostForm("project_id"), 10, 64)
	year, _ := strconv.Atoi(c.PostForm("year"))
	month, _ := strconv.Atoi(c.PostForm("month"))

	tmpPath := "/tmp/usage-import-" + file.Filename
	if err := c.SaveUploadedFile(file, tmpPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer os.Remove(tmpPath)

	result, err := service.ImportUsageExcel(pid, year, month, tmpPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

// ??? Backup ???

func backupExport(c *gin.Context) {
	data, err := service.ExportBackup()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Header("Content-Type", "application/json")
	c.Header("Content-Disposition", "attachment; filename=billapp-backup.json")
	c.Data(http.StatusOK, "application/json", data)
}

func backupImport(c *gin.Context) {
	var data service.BackupData
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	count, err := service.ImportBackup(data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"count": count})
}

func backupReset(c *gin.Context) {
	if err := service.ResetAll(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
