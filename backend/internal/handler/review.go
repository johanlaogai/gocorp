package handler

import (
	"strconv"

	"b2b-website/internal/model"
	"b2b-website/pkg/database"
	"b2b-website/pkg/response"
	"b2b-website/pkg/utils"

	"github.com/gin-gonic/gin"
)

type ReviewHandler struct{}

func NewReviewHandler() *ReviewHandler {
	return &ReviewHandler{}
}

// List 评价列表（公开）
func (h *ReviewHandler) List(c *gin.Context) {
	pagination := utils.GetPagination(c)

	var reviews []model.Review
	var total int64

	query := database.DB.Model(&model.Review{}).Where("is_approved = ?", true)

	// 产品筛选
	if productID := c.Query("product_id"); productID != "" {
		query = query.Where("product_id = ?", productID)
	}

	// 是否精选
	if featured := c.Query("featured"); featured == "true" {
		query = query.Where("is_featured = ?", true)
	}

	query.Count(&total)

	if err := query.Preload("Product").
		Order("created_at DESC").
		Offset(pagination.Offset).Limit(pagination.PageSize).
		Find(&reviews).Error; err != nil {
		response.ServerError(c, "获取评价列表失败")
		return
	}

	response.Page(c, reviews, total, pagination.Page, pagination.PageSize)
}

// AdminList 评价列表（后台）
func (h *ReviewHandler) AdminList(c *gin.Context) {
	pagination := utils.GetPagination(c)

	var reviews []model.Review
	var total int64

	query := database.DB.Model(&model.Review{})

	// 审核状态筛选
	if approved := c.Query("approved"); approved != "" {
		query = query.Where("is_approved = ?", approved == "true")
	}

	// 搜索
	if keyword := c.Query("keyword"); keyword != "" {
		query = query.Where("name LIKE ? OR company LIKE ? OR content LIKE ?",
			"%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}

	query.Count(&total)

	if err := query.Preload("Product").
		Order("created_at DESC").
		Offset(pagination.Offset).Limit(pagination.PageSize).
		Find(&reviews).Error; err != nil {
		response.ServerError(c, "获取评价列表失败")
		return
	}

	response.Page(c, reviews, total, pagination.Page, pagination.PageSize)
}

// Create 创建评价（后台）
func (h *ReviewHandler) Create(c *gin.Context) {
	var review model.Review
	if err := c.ShouldBindJSON(&review); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}

	if err := database.DB.Create(&review).Error; err != nil {
		response.ServerError(c, "创建评价失败")
		return
	}

	response.Success(c, review)
}

// Update 更新评价
func (h *ReviewHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var review model.Review
	if err := database.DB.First(&review, id).Error; err != nil {
		response.NotFound(c, "评价不存在")
		return
	}

	var req model.Review
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}

	updates := map[string]interface{}{
		"name":        req.Name,
		"company":     req.Company,
		"position":    req.Position,
		"avatar":      req.Avatar,
		"content":     req.Content,
		"rating":      req.Rating,
		"product_id":  req.ProductID,
		"is_approved": req.IsApproved,
		"is_featured": req.IsFeatured,
	}

	if err := database.DB.Model(&review).Updates(updates).Error; err != nil {
		response.ServerError(c, "更新评价失败")
		return
	}

	response.Success(c, review)
}

// Approve 审核评价
func (h *ReviewHandler) Approve(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var req struct {
		IsApproved bool `json:"is_approved"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}

	if err := database.DB.Model(&model.Review{}).Where("id = ?", id).
		Update("is_approved", req.IsApproved).Error; err != nil {
		response.ServerError(c, "操作失败")
		return
	}

	response.SuccessWithMessage(c, "操作成功", nil)
}

// Delete 删除评价
func (h *ReviewHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	if err := database.DB.Delete(&model.Review{}, id).Error; err != nil {
		response.ServerError(c, "删除失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}
