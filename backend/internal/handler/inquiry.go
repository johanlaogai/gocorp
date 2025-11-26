package handler

import (
	"strconv"

	"b2b-website/internal/model"
	"b2b-website/pkg/database"
	"b2b-website/pkg/response"
	"b2b-website/pkg/utils"

	"github.com/gin-gonic/gin"
)

type InquiryHandler struct{}

func NewInquiryHandler() *InquiryHandler {
	return &InquiryHandler{}
}

// Create 创建咨询（公开）
func (h *InquiryHandler) Create(c *gin.Context) {
	var inquiry model.Inquiry
	if err := c.ShouldBindJSON(&inquiry); err != nil {
		response.BadRequest(c, "请填写必要信息")
		return
	}

	// 获取客户端IP
	inquiry.IP = c.ClientIP()
	inquiry.Status = model.InquiryStatusPending

	if err := database.DB.Create(&inquiry).Error; err != nil {
		response.ServerError(c, "提交失败，请稍后重试")
		return
	}

	response.SuccessWithMessage(c, "感谢您的咨询，我们会尽快与您联系", nil)
}

// AdminList 咨询列表（后台）
func (h *InquiryHandler) AdminList(c *gin.Context) {
	pagination := utils.GetPagination(c)

	var inquiries []model.Inquiry
	var total int64

	query := database.DB.Model(&model.Inquiry{})

	// 状态筛选
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	// 搜索
	if keyword := c.Query("keyword"); keyword != "" {
		query = query.Where("name LIKE ? OR email LIKE ? OR company LIKE ?",
			"%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}

	query.Count(&total)

	if err := query.Preload("Product").
		Order("created_at DESC").
		Offset(pagination.Offset).Limit(pagination.PageSize).
		Find(&inquiries).Error; err != nil {
		response.ServerError(c, "获取咨询列表失败")
		return
	}

	response.Page(c, inquiries, total, pagination.Page, pagination.PageSize)
}

// Detail 咨询详情
func (h *InquiryHandler) Detail(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var inquiry model.Inquiry
	if err := database.DB.Preload("Product").First(&inquiry, id).Error; err != nil {
		response.NotFound(c, "咨询不存在")
		return
	}

	response.Success(c, inquiry)
}

// UpdateStatus 更新咨询状态
func (h *InquiryHandler) UpdateStatus(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var req struct {
		Status    string `json:"status" binding:"required"`
		AdminNote string `json:"admin_note"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}

	updates := map[string]interface{}{
		"status":     req.Status,
		"admin_note": req.AdminNote,
	}

	if err := database.DB.Model(&model.Inquiry{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		response.ServerError(c, "更新失败")
		return
	}

	response.SuccessWithMessage(c, "更新成功", nil)
}

// Delete 删除咨询
func (h *InquiryHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	if err := database.DB.Delete(&model.Inquiry{}, id).Error; err != nil {
		response.ServerError(c, "删除失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

// Export 导出咨询数据
func (h *InquiryHandler) Export(c *gin.Context) {
	var inquiries []model.Inquiry

	query := database.DB.Model(&model.Inquiry{})

	// 状态筛选
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Order("created_at DESC").Find(&inquiries).Error; err != nil {
		response.ServerError(c, "导出失败")
		return
	}

	// TODO: 生成CSV/Excel文件
	response.Success(c, inquiries)
}
