package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

type JSONB map[string]interface{}

func (j JSONB) Value() (driver.Value, error) {
	return json.Marshal(j)
}

func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = make(map[string]interface{})
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, j)
}

type Item struct {
	ID          int            `json:"id" gorm:"primaryKey"`
	Name        string         `json:"name" gorm:"not null"`
	Brand       string         `json:"brand" gorm:"not null"`
	Category    string         `json:"category" gorm:"not null"`
	ProductCode string         `json:"product_code" gorm:"column:product_code;not null"`
	BranchID    int            `json:"branch_id" gorm:"column:branch_id;not null;index"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

type Variant struct {
	ID           int            `json:"id" gorm:"primaryKey"`
	ItemID       int            `json:"item_id" gorm:"column:item_id;not null;index"`
	VariantName  string         `json:"variant_name" gorm:"column:variant_name;not null"`
	SellingPrice float64        `json:"selling_price" gorm:"column:selling_price;type:decimal(10,2);not null"`
	CostPrice    float64        `json:"cost_price" gorm:"column:cost_price;type:decimal(10,2);not null"`
	Quantity     int            `json:"quantity" gorm:"not null;default:0"`
	Properties   JSONB          `json:"properties" gorm:"type:jsonb"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
	Item         *Item          `json:"item,omitempty" gorm:"foreignKey:ItemID"`
}

type AuditLog struct {
	ID         int       `json:"id" gorm:"primaryKey"`
	User       string    `json:"user" gorm:"column:user_name;not null"`
	EntityType string    `json:"entity_type" gorm:"column:entity_type;not null;index:idx_audit_user_entity"`
	EntityID   int       `json:"entity_id" gorm:"column:entity_id;not null;index:idx_audit_user_entity"`
	Action     string    `json:"action" gorm:"not null"`
	Changes    JSONB     `json:"changes" gorm:"type:jsonb;not null"`
	Timestamp  time.Time `json:"timestamp" gorm:"index:idx_audit_timestamp;index:idx_audit_user_entity"`
}

func (AuditLog) TableName() string {
	return "audit_logs"
}

type ActivityFeedItem struct {
	User       string                   `json:"user"`
	EntityType string                   `json:"entity_type"`
	EntityID   int                      `json:"entity_id"`
	EntityName string                   `json:"entity_name"`
	Actions    []map[string]interface{} `json:"actions"`
	FirstAt    time.Time                `json:"first_at"`
	LastAt     time.Time                `json:"last_at"`
	Count      int                      `json:"count"`
}
