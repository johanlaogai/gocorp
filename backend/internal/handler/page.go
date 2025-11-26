package handler

import (
	"strconv"

	"b2b-website/internal/model"
	"b2b-website/pkg/database"
	"b2b-website/pkg/response"
	"b2b-website/pkg/utils"

	"github.com/gin-gonic/gin"
)

type PageHandler struct{}

func NewPageHandler() *PageHandler {
	return &PageHandler{}
}

// Detail 页面详情（公开）
func (h *PageHandler) Detail(c *gin.Context) {
	slug := c.Param("slug")

	var page model.Page
	if err := database.DB.Where("slug = ? AND status = ?", slug, model.StatusPublished).
		First(&page).Error; err != nil {
		response.NotFound(c, "页面不存在")
		return
	}

	response.Success(c, page)
}

// AdminList 页面列表（后台）
func (h *PageHandler) AdminList(c *gin.Context) {
	pagination := utils.GetPagination(c)

	var pages []model.Page
	var total int64

	query := database.DB.Model(&model.Page{})

	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	query.Count(&total)

	if err := query.Order("created_at DESC").
		Offset(pagination.Offset).Limit(pagination.PageSize).
		Find(&pages).Error; err != nil {
		response.ServerError(c, "获取页面列表失败")
		return
	}

	response.Page(c, pages, total, pagination.Page, pagination.PageSize)
}

// Create 创建页面
func (h *PageHandler) Create(c *gin.Context) {
	var page model.Page
	if err := c.ShouldBindJSON(&page); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}

	if page.Slug == "" {
		page.Slug = utils.GenerateSlug(page.Title)
	}

	if err := database.DB.Create(&page).Error; err != nil {
		response.ServerError(c, "创建页面失败")
		return
	}

	response.Success(c, page)
}

// Update 更新页面
func (h *PageHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var page model.Page
	if err := database.DB.First(&page, id).Error; err != nil {
		response.NotFound(c, "页面不存在")
		return
	}

	var req model.Page
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}

	updates := map[string]interface{}{
		"title":            req.Title,
		"slug":             req.Slug,
		"content":          req.Content,
		"template":         req.Template,
		"status":           req.Status,
		"meta_title":       req.MetaTitle,
		"meta_description": req.MetaDescription,
		"meta_keywords":    req.MetaKeywords,
	}

	if err := database.DB.Model(&page).Updates(updates).Error; err != nil {
		response.ServerError(c, "更新页面失败")
		return
	}

	response.Success(c, page)
}

// Delete 删除页面
func (h *PageHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	if err := database.DB.Delete(&model.Page{}, id).Error; err != nil {
		response.ServerError(c, "删除页面失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}
