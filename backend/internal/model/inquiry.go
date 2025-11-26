package model

// Inquiry 咨询/留言
type Inquiry struct {
	BaseModel
	Name      string `gorm:"size:100;not null" json:"name"`
	Email     string `gorm:"size:255;not null" json:"email"`
	Phone     string `gorm:"size:50" json:"phone"`
	Company   string `gorm:"size:200" json:"company"`
	Subject   string `gorm:"size:255" json:"subject"`
	Message   string `gorm:"type:text;not null" json:"message"`
	ProductID *uint  `gorm:"index" json:"product_id"`
	Source    string `gorm:"size:50" json:"source"` // contact, product, popup
	Status    string `gorm:"size:20;default:pending;index" json:"status"`
	AdminNote string `gorm:"type:text" json:"admin_note"`
	RepliedAt *int64 `json:"replied_at"`
	IP        string `gorm:"size:50" json:"ip"`

	Product *Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
}

func (Inquiry) TableName() string {
	return "inquiries"
}
