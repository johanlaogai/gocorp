package model

// Setting 网站设置
type Setting struct {
	ID    uint   `gorm:"primaryKey" json:"id"`
	Key   string `gorm:"size:100;uniqueIndex;not null" json:"key"`
	Value string `gorm:"type:text" json:"value"`
	Type  string `gorm:"size:20;default:text" json:"type"` // text, json, html
	Group string `gorm:"size:50;index" json:"group"`       // general, seo, contact, social
}

func (Setting) TableName() string {
	return "settings"
}

// Banner 轮播图/横幅
type Banner struct {
	BaseModel
	Title       string `gorm:"size:255" json:"title"`
	Subtitle    string `gorm:"size:500" json:"subtitle"`
	Image       string `gorm:"size:500;not null" json:"image"`
	MobileImage string `gorm:"size:500" json:"mobile_image"`
	Link        string `gorm:"size:500" json:"link"`
	Position    string `gorm:"size:50;default:home;index" json:"position"` // home, product, etc.
	Sort        int    `gorm:"default:0" json:"sort"`
	IsActive    bool   `gorm:"default:true" json:"is_active"`
}

func (Banner) TableName() string {
	return "banners"
}
