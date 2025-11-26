package model

// Review 客户评价
type Review struct {
	BaseModel
	Name       string `gorm:"size:100;not null" json:"name"`
	Company    string `gorm:"size:200" json:"company"`
	Position   string `gorm:"size:100" json:"position"`
	Avatar     string `gorm:"size:500" json:"avatar"`
	Content    string `gorm:"type:text;not null" json:"content"`
	Rating     int    `gorm:"default:5" json:"rating"` // 1-5星
	ProductID  *uint  `gorm:"index" json:"product_id"`
	IsApproved bool   `gorm:"default:false;index" json:"is_approved"`
	IsFeatured bool   `gorm:"default:false" json:"is_featured"`

	Product *Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
}

func (Review) TableName() string {
	return "reviews"
}
