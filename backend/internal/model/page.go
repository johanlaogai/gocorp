package model

// Page 静态页面（关于我们、联系方式等）
type Page struct {
	BaseModel
	Title           string `gorm:"size:255;not null" json:"title"`
	Slug            string `gorm:"size:100;uniqueIndex;not null" json:"slug"`
	Content         string `gorm:"type:longtext" json:"content"`
	Template        string `gorm:"size:50;default:default" json:"template"` // default, about, contact
	Status          string `gorm:"size:20;default:draft" json:"status"`
	MetaTitle       string `gorm:"size:255" json:"meta_title"`
	MetaDescription string `gorm:"size:500" json:"meta_description"`
	MetaKeywords    string `gorm:"size:255" json:"meta_keywords"`
}

func (Page) TableName() string {
	return "pages"
}

// FAQ 常见问题
type FAQ struct {
	BaseModel
	Question   string `gorm:"size:500;not null" json:"question"`
	Answer     string `gorm:"type:text;not null" json:"answer"`
	CategoryID *uint  `gorm:"index" json:"category_id"`
	Sort       int    `gorm:"default:0" json:"sort"`
	IsActive   bool   `gorm:"default:true" json:"is_active"`

	Category *Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
}

func (FAQ) TableName() string {
	return "faqs"
}
