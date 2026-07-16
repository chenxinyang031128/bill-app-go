package model

import "time"

type Bill struct {
	ID           int64      `json:"id" gorm:"primaryKey;autoIncrement"`
	Name         string     `json:"name" gorm:"not null"`
	ProjectID    int64      `json:"projectId" gorm:"not null;index"`
	Year         int        `json:"year"`
	Month        int        `json:"month"`
	SubCount     int        `json:"subCount"`
	Total        float64    `json:"total"`
	Status       string     `json:"status" gorm:"default:'pending'"`
	RejectReason string     `json:"rejectReason"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`

	Items []BillItem `json:"items" gorm:"foreignKey:BillID"`
}

func (Bill) TableName() string { return "bills" }

type BillItem struct {
	ID             int64        `json:"id" gorm:"primaryKey;autoIncrement"`
	BillID         int64        `json:"billId" gorm:"not null;index"`
	SubProjectID   int64        `json:"subProjectId" gorm:"not null;index"`
	SubProjectName string       `json:"subProjectName"`
	Dept           string       `json:"dept"`
	SubTotal       float64      `json:"subTotal"`
	CreatedAt      time.Time    `json:"createdAt"`
	UpdatedAt      time.Time    `json:"updatedAt"`

	Services []BillService `json:"services" gorm:"foreignKey:BillItemID"`
}

func (BillItem) TableName() string { return "bill_items" }

type BillService struct {
	ID         int64   `json:"id" gorm:"primaryKey;autoIncrement"`
	BillItemID int64   `json:"billItemId" gorm:"not null;index"`
	Name       string  `json:"name"`
	Unit       string  `json:"unit"`
	Price      float64 `json:"price"`
	Qty        int     `json:"qty"`
	Amount     float64 `json:"amount"`
}

func (BillService) TableName() string { return "bill_services" }
