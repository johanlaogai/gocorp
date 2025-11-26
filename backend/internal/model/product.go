package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
)

// StringSlice 自定义类型用于存储JSON数组
type StringSlice []string

func (s StringSlice) Value() (driver.Value, error) {
	return json.Marshal(s)
}

func (s *StringSlice) Scan(value interface{}) error {
	if value == nil {
		*s = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(bytes, s)
}

// Product 产品
type Product struct {
	BaseModel
	Name            string      `gorm:"size:255;not null" json:"name"`
	Slug            string      `gorm:"size:255;uniqueIndex;not null" json:"slug"`
	SKU             string      `gorm:"size:100;index" json:"sku"`
	ShortDesc       string      `gorm:"size:500" json:"short_desc"`
	Description     string      `gorm:"type:text" json:"description"`
	Specifications  string      `gorm:"type:text" json:"specifications"` // JSON格式的规格参数
	Images          StringSlice `gorm:"type:json" json:"images"`
	CoverImage      string      `gorm:"size:500" json:"cover_image"`
	CategoryID      uint        `gorm:"index" json:"category_id"`
	Status          string      `gorm:"size:20;default:draft;index" json:"status"`
	IsFeatured      bool        `gorm:"default:false" json:"is_featured"`
	Sort            int         `gorm:"default:0" json:"sort"`
	ViewCount       int         `gorm:"default:0" json:"view_count"`
	MetaTitle       string      `gorm:"size:255" json:"meta_title"`
	MetaDescription string      `gorm:"size:500" json:"meta_description"`
	MetaKeywords    string      `gorm:"size:255" json:"meta_keywords"`

	// 关联
	Category *Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Tags     []Tag     `gorm:"many2many:product_tags;" json:"tags,omitempty"`
}

func (Product) TableName() string {
	return "products"
}

// ProductTag 产品标签关联表
type ProductTag struct {
	ProductID uint `gorm:"primaryKey"`
	TagID     uint `gorm:"primaryKey"`
}

func (ProductTag) TableName() string {
	return "product_tags"
}
