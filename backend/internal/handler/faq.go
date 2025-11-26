package handler

import (
	"strconv"

	"b2b-website/internal/model"
	"b2b-website/pkg/database"
	"b2b-website/pkg/response"
	"b2b-website/pkg/utils"

	"github.com/gin-gonic/gin"
)

type FAQHandler struct{}

func NewFAQHandler() *FAQHandler {
	return &FAQHandler{}
}

// List FAQ列表（公开）
func (h *FAQHandler) List(c *gin.Context) {
	var faqs []model.FAQ

	query := database.DB.Model(&model.FAQ{}).Where("is_active = ?", true)

	if categoryID := c.Query("category_id"); categoryID != "" {
		query = query.Where("category_id = ?", categoryID)
	}

	if err := query.Preload("Category").Order("sort ASC").Find(&faqs).Error; err != nil {
		response.ServerError(c, "获取FAQ列表失败")
		return
	}

	response.Success(c, faqs)
}

// AdminList FAQ列表（后台）
func (h *FAQHandler) AdminList(c *gin.Context) {
	pagination := utils.GetPagination(c)

	var faqs []model.FAQ
	var total int64

	query := database.DB.Model(&model.FAQ{})

	if active := c.Query("active"); active != "" {
		query = query.Where("is_active = ?", active == "true")
	}

	query.Count(&total)

	if err := query.Preload("Category").
		Order("sort ASC").
		Offset(pagination.Offset).Limit(pagination.PageSize).
		Find(&faqs).Error; err != nil {
		response.ServerError(c, "获取FAQ列表失败")
		return
	}

	response.Page(c, faqs, total, pagination.Page, pagination.PageSize)
}

// Create 创建FAQ
func (h *FAQHandler) Create(c *gin.Context) {
	var faq model.FAQ
	if err := c.ShouldBindJSON(&faq); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}

	if err := database.DB.Create(&faq).Error; err != nil {
		response.ServerError(c, "创建FAQ失败")
		return
	}

	response.Success(c, faq)
}

// Update 更新FAQ
func (h *FAQHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var faq model.FAQ
	if err := database.DB.First(&faq, id).Error; err != nil {
		response.NotFound(c, "FAQ不存在")
		return
	}

	var req model.FAQ
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}

	updates := map[string]interface{}{
		"question":    req.Question,
		"answer":      req.Answer,
		"category_id": req.CategoryID,
		"sort":        req.Sort,
		"is_active":   req.IsActive,
	}

	if err := database.DB.Model(&faq).Updates(updates).Error; err != nil {
		response.ServerError(c, "更新FAQ失败")
		return
	}

	response.Success(c, faq)
}

// Delete 删除FAQ
func (h *FAQHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	if err := database.DB.Delete(&model.FAQ{}, id).Error; err != nil {
		response.ServerError(c, "删除FAQ失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}
