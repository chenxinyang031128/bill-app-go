package service

import (
	"bill-app-go/internal/database"
	"bill-app-go/internal/model"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

// readExcelRows opens any supported spreadsheet file (.xlsx, .xls, .pdf) and returns all rows.
func readExcelRows(filePath string) ([][]string, error) {
	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".xls":
		return readXlsRows(filePath)
	case ".pdf":
		return readPdfRows(filePath)
	}
	// .xlsx and others — use excelize
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("Excel无工作表")
	}
	return f.GetRows(sheets[0])
}

// ─── Govcloud Import (multi-file) ───

// ImportGovcloudResult holds the result of a govcloud import.
type ImportGovcloudResult struct {
	SubProjects int         `json:"subProjects"`
	UsageCount  int         `json:"usageCount"`
	AutoBills   []model.Bill `json:"autoBills"`
}

// ImportGovcloudExcel handles the new multi-file import flow.
func ImportGovcloudExcel(projectID int64, newProjectName string, year, month int,
	pricePath, resourcePath, manualPath, mappingPath string) (*ImportGovcloudResult, error) {

	// If new project, create it
	if projectID == 0 && newProjectName != "" {
		p, err := CreateProject(newProjectName)
		if err != nil {
			return nil, fmt.Errorf("创建项目失败: %w", err)
		}
		projectID = p.ID
	}
	if projectID == 0 {
		return nil, fmt.Errorf("请选择目标项目或输入新项目名称")
	}

	result := &ImportGovcloudResult{}

	// 1. Parse price file → Catalog entries
	if pricePath != "" {
		count, err := importPriceFile(projectID, pricePath)
		if err != nil {
			return nil, fmt.Errorf("解析价格表失败: %w", err)
		}
		_ = count // catalog items created
	}

	// 2. Parse resource file → SubProjects + Usage entries
	if resourcePath != "" {
		spCount, uCount, err := importResourceFile(projectID, year, month, resourcePath, mappingPath)
		if err != nil {
			return nil, fmt.Errorf("解析资源表失败: %w", err)
		}
		result.SubProjects = spCount
		result.UsageCount = uCount
	}

	// 3. Parse manual file (optional) → additional Usage entries
	if manualPath != "" {
		uCount, err := importManualFile(projectID, year, month, manualPath)
		if err != nil {
			return nil, fmt.Errorf("解析手工录入表失败: %w", err)
		}
		result.UsageCount += uCount
	}

	// 4. Auto-generate bill
	bill, err := GenerateBill(projectID, year, month)
	if err != nil {
		// Not fatal — bill may already exist or no usage
		fmt.Printf("auto-generate bill: %v\n", err)
	} else {
		result.AutoBills = append(result.AutoBills, *bill)
	}

	return result, nil
}

// importPriceFile parses the price Excel and creates Catalog entries.
func importPriceFile(projectID int64, filePath string) (int, error) {
	rows, err := readExcelRows(filePath)
	if err != nil {
		return 0, err
	}

	headerMap, headerRow := buildHeaderMap(rows)
	getCol := func(aliases ...string) int {
		return findCol(headerMap, aliases...)
	}

	// Debug: print header row and column mappings
	fmt.Printf("=== importPriceFile debug ===\n")
	fmt.Printf("total rows: %d, header at row %d\n", len(rows), headerRow)
	if len(rows) > headerRow {
		fmt.Printf("header row: %v\n", rows[headerRow])
	}

	catCol := getCol("服务类别", "分类", "类别")
	contentCol := getCol("服务内容", "服务名称", "名称", "规格型号", "规格")
	unitCol := getCol("单位", "计费单位")
	priceCol := getCol("报价", "单价", "价格", "月租费")
	cpuCol := getCol("CPU", "cpu", "核数")
	memCol := getCol("内存", "mem", "memory", "GB")
	remarkCol := getCol("备注", "说明")
	storageTypeCol := getCol("存储类型", "磁盘类型")
	storageSizeCol := getCol("存储大小", "磁盘大小", "容量")

	fmt.Printf("catCol=%d contentCol=%d unitCol=%d priceCol=%d cpuCol=%d memCol=%d\n", catCol, contentCol, unitCol, priceCol, cpuCol, memCol)
	fmt.Printf("=== end header debug ===\n")

	count := 0
	for i, r := range rows {
		if i <= headerRow {
			continue
		}
		category := safeCell(r, catCol)
		content := safeCell(r, contentCol)
		if content == "" {
			fmt.Printf("row %d: skipped (empty content)\n", i)
			continue
		}
		rawPrice := safeCell(r, priceCol)
		price := parsePrice(rawPrice)
		fmt.Printf("row %d: content=%q rawPrice=%q parsedPrice=%f\n", i, content, rawPrice, price)
		cpu, _ := strconv.Atoi(safeCell(r, cpuCol))
		mem, _ := strconv.Atoi(safeCell(r, memCol))

		c := model.Catalog{
			ProjectID:   projectID,
			Category:    category,
			Content:     content,
			Unit:        safeCell(r, unitCol),
			Price:       price,
			CPU:         cpu,
			Mem:         mem,
			Remark:      safeCell(r, remarkCol),
			StorageType: normalizeStorageType(safeCell(r, storageTypeCol)),
			StorageSize: 0,
		}
		if ss, _ := strconv.Atoi(safeCell(r, storageSizeCol)); ss > 0 {
			c.StorageSize = ss
		}
		if err := database.DB.Create(&c).Error; err != nil {
			fmt.Printf("warning: skip catalog row %d (content=%s): %v\n", i, content, err)
			continue
		}
		count++
	}
	return count, nil
}

// importResourceFile parses the resource Excel and creates SubProjects + Usage.
func importResourceFile(projectID int64, year, month int, filePath, mappingPath string) (int, int, error) {
	rows, err := readExcelRows(filePath)
	if err != nil {
		return 0, 0, err
	}

	// Load mapping if provided
	mapping := map[string]string{}
	if mappingPath != "" {
		mapping, _ = loadMapping(mappingPath)
	}

	headerMap, headerRow := buildHeaderMap(rows)
	getCol := func(aliases ...string) int {
		return findCol(headerMap, aliases...)
	}

	hostCol := getCol("主机名称", "名称", "资源名称", "实例名称")
	specCol := getCol("规格型号", "规格", "服务内容", "服务名称")
	catCol := getCol("分类", "类别", "服务类别")
	unitCol := getCol("计费单位", "单位")
	qtyCol := getCol("数量", "台数")
	deptCol := getCol("部门", "委办局", "使用部门")

	// Load existing catalogs for this project
	var catalogs []model.Catalog
	database.DB.Where("project_id = ? OR project_id = 0", projectID).Find(&catalogs)
	catByName := map[string]int64{}
	for _, c := range catalogs {
		catByName[c.Content] = c.ID
		catByName[strings.ToLower(c.Content)] = c.ID
	}

	deptMap := map[string]int64{} // dept → sub_project id
	spCount := 0
	uCount := 0

	for i, r := range rows {
		if i <= headerRow {
			continue
		}
		dept := safeCell(r, deptCol)
		if dept == "" {
			dept = "默认部门"
		}
		spec := safeCell(r, specCol)
		if spec == "" {
			spec = safeCell(r, hostCol)
		}
		// Apply mapping
		if mapped, ok := mapping[strings.TrimSpace(spec)]; ok {
			spec = mapped
		}

		// Create sub-project per dept if not exists
		if _, ok := deptMap[dept]; !ok {
			sp := model.SubProject{ProjectID: projectID, Name: dept, Dept: dept}
			database.DB.Create(&sp)
			deptMap[dept] = sp.ID
			spCount++
		}

		// Find catalog by spec name
		catID, ok := catByName[spec]
		if !ok {
			catID, ok = catByName[strings.ToLower(spec)]
		}
		if !ok {
			// Auto-create a catalog entry
			price := parsePrice(safeCell(r, findCol(headerMap, "单价", "价格")))
			c := model.Catalog{
				ProjectID: projectID,
				Content:   spec,
				Category:  safeCell(r, catCol),
				Unit:      safeCell(r, unitCol),
				Price:     price,
			}
			database.DB.Create(&c)
			catID = c.ID
			catByName[spec] = c.ID
			catByName[strings.ToLower(spec)] = c.ID
		}

		qty, _ := strconv.Atoi(safeCell(r, qtyCol))
		if qty == 0 {
			qty = 1
		}

		u := model.Usage{
			ProjectID:    projectID,
			SubProjectID: deptMap[dept],
			ServiceID:    catID,
			Year:         year,
			Month:        month,
			Quantity:     qty,
		}
		database.DB.Create(&u)
		uCount++
	}

	return spCount, uCount, nil
}

// importManualFile parses a manual entry Excel (same format as resource).
func importManualFile(projectID int64, year, month int, filePath string) (int, error) {
	rows, err := readExcelRows(filePath)
	if err != nil {
		return 0, err
	}

	headerMap, headerRow := buildHeaderMap(rows)

	// Load existing catalogs
	var catalogs []model.Catalog
	database.DB.Where("project_id = ? OR project_id = 0", projectID).Find(&catalogs)
	catByName := map[string]int64{}
	for _, c := range catalogs {
		catByName[c.Content] = c.ID
	}

	// Load existing sub-projects
	var project model.Project
	database.DB.Preload("SubProjects").First(&project, projectID)
	deptMap := map[string]int64{}
	for _, sp := range project.SubProjects {
		deptMap[sp.Dept] = sp.ID
	}

	count := 0
	for i, r := range rows {
		if i <= headerRow {
			continue
		}
		spec := safeCell(r, findCol(headerMap, "规格型号", "规格", "服务内容", "服务名称"))
		dept := safeCell(r, findCol(headerMap, "部门", "委办局", "使用部门"))
		if dept == "" {
			dept = "默认部门"
		}
		qty, _ := strconv.Atoi(safeCell(r, findCol(headerMap, "数量", "台数")))
		if qty == 0 {
			qty = 1
		}

		catID, ok := catByName[spec]
		if !ok {
			price := parsePrice(safeCell(r, findCol(headerMap, "单价", "价格", "报价")))
			c := model.Catalog{
				ProjectID: projectID,
				Content:   spec,
				Category:  safeCell(r, findCol(headerMap, "分类", "类别", "服务类别")),
				Unit:      safeCell(r, findCol(headerMap, "单位", "计费单位")),
				Price:     price,
			}
			database.DB.Create(&c)
			catID = c.ID
			catByName[spec] = c.ID
		}

		spID, ok := deptMap[dept]
		if !ok {
			sp := model.SubProject{ProjectID: projectID, Name: dept, Dept: dept}
			database.DB.Create(&sp)
			spID = sp.ID
			deptMap[dept] = sp.ID
		}

		u := model.Usage{
			ProjectID:    projectID,
			SubProjectID: spID,
			ServiceID:    catID,
			Year:         year,
			Month:        month,
			Quantity:     qty,
		}
		database.DB.Create(&u)
		count++
	}

	return count, nil
}

// ─── Catalog Import ───

// ImportCatalogResult holds catalog import result.
type ImportCatalogResult struct {
	Imported int `json:"imported"`
	Skipped  int `json:"skipped"`
}

// ImportCatalogExcel imports catalog items from an Excel file.
func ImportCatalogExcel(projectID int64, filePath string) (*ImportCatalogResult, error) {
	rows, err := readExcelRows(filePath)
	if err != nil {
		return nil, err
	}

	result := &ImportCatalogResult{}
	headerMap, headerRow := buildHeaderMap(rows)
	getCol := func(aliases ...string) int {
		return findCol(headerMap, aliases...)
	}

	catCol := getCol("服务类别", "分类", "类别")
	contentCol := getCol("服务内容", "服务名称", "名称", "规格型号")
	unitCol := getCol("单位", "计费单位")
	priceCol := getCol("报价", "单价", "价格")
	cpuCol := getCol("CPU", "cpu", "核数")
	memCol := getCol("内存", "mem")
	remarkCol := getCol("备注", "说明")

	for i, r := range rows {
		if i <= headerRow {
			continue
		}
		content := safeCell(r, contentCol)
		if content == "" {
			result.Skipped++
			continue
		}
		price := parsePrice(safeCell(r, priceCol))
		cpu, _ := strconv.Atoi(safeCell(r, cpuCol))
		mem, _ := strconv.Atoi(safeCell(r, memCol))

		// Check duplicate
		var existing model.Catalog
		if err := database.DB.Where("project_id = ? AND content = ?", projectID, content).First(&existing).Error; err == nil {
			result.Skipped++
			continue
		}

		c := model.Catalog{
			ProjectID: projectID,
			Category:  safeCell(r, catCol),
			Content:   content,
			Unit:      safeCell(r, unitCol),
			Price:     price,
			CPU:       cpu,
			Mem:       mem,
			Remark:    safeCell(r, remarkCol),
		}
		database.DB.Create(&c)
		result.Imported++
	}

	return result, nil
}

// ─── Usage Import ───

// ImportUsageResult holds usage import result.
type ImportUsageResult struct {
	Imported int `json:"imported"`
	Skipped  int `json:"skipped"`
}

// ImportUsageExcel imports usage records from an Excel file.
func ImportUsageExcel(projectID int64, year, month int, filePath string) (*ImportUsageResult, error) {
	rows, err := readExcelRows(filePath)
	if err != nil {
		return nil, err
	}

	result := &ImportUsageResult{}
	headerMap, headerRow := buildHeaderMap(rows)
	getCol := func(aliases ...string) int {
		return findCol(headerMap, aliases...)
	}

	spCol := getCol("子项目", "业务系统", "业务系统名称")
	deptCol := getCol("部门", "委办局", "使用部门")
	svcCol := getCol("服务内容", "服务名称", "规格型号", "规格")
	qtyCol := getCol("数量", "台数")

	// Load catalogs
	var catalogs []model.Catalog
	database.DB.Where("project_id = ? OR project_id = 0", projectID).Find(&catalogs)
	catByName := map[string]int64{}
	for _, c := range catalogs {
		catByName[c.Content] = c.ID
	}

	// Load sub-projects
	var project model.Project
	database.DB.Preload("SubProjects").First(&project, projectID)
	deptMap := map[string]int64{}
	for _, sp := range project.SubProjects {
		deptMap[sp.Name] = sp.ID
		deptMap[sp.Dept] = sp.ID
	}

	for i, r := range rows {
		if i <= headerRow {
			continue
		}
		svcName := safeCell(r, svcCol)
		if svcName == "" {
			result.Skipped++
			continue
		}
		qty, _ := strconv.Atoi(safeCell(r, qtyCol))
		if qty == 0 {
			qty = 1
		}

		catID, ok := catByName[svcName]
		if !ok {
			result.Skipped++
			continue
		}

		dept := safeCell(r, deptCol)
		spName := safeCell(r, spCol)
		if dept == "" && spName == "" {
			dept = "默认部门"
		}
		spID, ok := deptMap[dept]
		if !ok {
			spID, ok = deptMap[spName]
		}
		if !ok {
			name := spName
			if name == "" {
				name = dept
			}
			sp := model.SubProject{ProjectID: projectID, Name: name, Dept: dept}
			database.DB.Create(&sp)
			spID = sp.ID
			deptMap[dept] = sp.ID
			deptMap[name] = sp.ID
		}

		// Upsert: check if usage already exists
		var existing model.Usage
		if err := database.DB.Where("project_id = ? AND sub_project_id = ? AND service_id = ? AND year = ? AND month = ?",
			projectID, spID, catID, year, month).First(&existing).Error; err == nil {
			existing.Quantity = qty
			database.DB.Save(&existing)
			result.Imported++
			continue
		}

		u := model.Usage{
			ProjectID:    projectID,
			SubProjectID: spID,
			ServiceID:    catID,
			Year:         year,
			Month:        month,
			Quantity:     qty,
		}
		database.DB.Create(&u)
		result.Imported++
	}

	return result, nil
}

// ─── Helpers ───

func buildHeaderMap(rows [][]string) (map[string]int, int) {
	hm := map[string]int{}
	if len(rows) == 0 {
		return hm, 0
	}

	// Known header keywords that indicate a real header row
	headerKeywords := []string{"服务内容", "服务名称", "规格型号", "规格", "名称", "报价", "单价", "价格", "单位", "数量", "部门", "类别", "分类", "CPU", "内存", "计费"}

	bestRow := -1
	bestScore := 0
	for i, row := range rows[:min(len(rows), 10)] {
		score := 0
		nonEmpty := 0
		for _, cell := range row {
			trimmed := strings.TrimSpace(cell)
			if trimmed != "" {
				nonEmpty++
			}
			for _, kw := range headerKeywords {
				if strings.Contains(trimmed, kw) || strings.Contains(kw, trimmed) {
					score++
					break
				}
			}
		}
		// A real header row should have at least 2 non-empty cells
		if nonEmpty >= 2 && score > bestScore {
			bestScore = score
			bestRow = i
		}
	}

	// Fallback to row 0 if no good match found
	if bestRow < 0 {
		bestRow = 0
	}

	for i, cell := range rows[bestRow] {
		hm[strings.TrimSpace(cell)] = i
	}
	return hm, bestRow
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func findCol(headerMap map[string]int, aliases ...string) int {
	// 1. Exact match
	for _, a := range aliases {
		if idx, ok := headerMap[a]; ok {
			return idx
		}
	}
	// 2. Partial match (alias is substring of header, or header is substring of alias)
	for _, a := range aliases {
		for header, idx := range headerMap {
			if header == "" {
				continue
			}
			if strings.Contains(header, a) || strings.Contains(a, header) {
				return idx
			}
		}
	}
	return -1
}

func safeCell(r []string, idx int) string {
	if idx >= 0 && idx < len(r) {
		return strings.TrimSpace(r[idx])
	}
	return ""
}

// parsePrice cleans a price string (removes currency symbols, thousands
// separators, unit suffixes, etc.) and returns the float64 value.
func parsePrice(raw string) float64 {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	// Remove currency symbols and common Chinese price units
	repl := []string{"¥", "￥", "$", "元", "/月", "/年", " "}
	for _, s := range repl {
		raw = strings.ReplaceAll(raw, s, "")
	}
	// Remove thousands separators (commas between digits)
	raw = strings.ReplaceAll(raw, ",", "")
	raw = strings.TrimSpace(raw)
	f, _ := strconv.ParseFloat(raw, 64)
	return f
}

func normalizeStorageType(raw string) string {
	raw = strings.ToLower(strings.TrimSpace(raw))
	if strings.Contains(raw, "ssd") {
		return "ssd"
	}
	if strings.Contains(raw, "sata") || strings.Contains(raw, "ehdd") || strings.Contains(raw, "hdd") {
		return "sata"
	}
	return raw
}

func loadMapping(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	m := map[string]string{}
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return m, nil
}
