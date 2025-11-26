package model

import "time"

// Article 文章/新闻
type Article struct {
	BaseModel
	Title           string     `gorm:"size:255;not null" json:"title"`
	Slug            string     `gorm:"size:255;uniqueIndex;not null" json:"slug"`
	Excerpt         string     `gorm:"size:500" json:"excerpt"`
	Content         string     `gorm:"type:longtext" json:"content"`
	CoverImage      string     `gorm:"size:500" json:"cover_image"`
	CategoryID      uint       `gorm:"index" json:"category_id"`
	AuthorID        uint       `gorm:"index" json:"author_id"`
	Status          string     `gorm:"size:20;default:draft;index" json:"status"`
	IsFeatured      bool       `gorm:"default:false" json:"is_featured"`
	ViewCount       int        `gorm:"default:0" json:"view_count"`
	PublishedAt     *time.Time `json:"published_at"`
	MetaTitle       string     `gorm:"size:255" json:"meta_title"`
	MetaDescription string     `gorm:"size:500" json:"meta_description"`
	MetaKeywords    string     `gorm:"size:255" json:"meta_keywords"`

	// 关联
	Category *Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Author   *User     `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
	Tags     []Tag     `gorm:"many2many:article_tags;" json:"tags,omitempty"`
}

func (Article) TableName() string {
	return "articles"
}

// ArticleTag 文章标签关联表
type ArticleTag struct {
	ArticleID uint `gorm:"primaryKey"`
	TagID     uint `gorm:"primaryKey"`
}

func (ArticleTag) TableName() string {
	return "article_tags"
}
