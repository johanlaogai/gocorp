package handler

import (
	"strconv"

	"b2b-website/internal/model"
	"b2b-website/pkg/database"
	"b2b-website/pkg/response"
	"b2b-website/pkg/utils"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct{}

func NewProductHandler() *ProductHandler {
	return &ProductHandler{}
}

// List 产品列表（公开）
func (h *ProductHandler) List(c *gin.Context) {
	pagination := utils.GetPagination(c)

	var products []model.Product
	var total int64

	query := database.DB.Model(&model.Product{}).Where("status = ?", model.StatusPublished)

	// 分类筛选
	if categoryID := c.Query("category_id"); categoryID != "" {
		query = query.Where("category_id = ?", categoryID)
	}

	// 搜索
	if keyword := c.Query("keyword"); keyword != "" {
		query = query.Where("name LIKE ? OR short_desc LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	// 是否精选
	if featured := c.Query("featured"); featured == "true" {
		query = query.Where("is_featured = ?", true)
	}

	query.Count(&total)

	// 排序
	orderBy := c.DefaultQuery("order_by", "sort")
	orderDir := c.DefaultQuery("order_dir", "asc")
	if orderDir != "asc" && orderDir != "desc" {
		orderDir = "asc"
	}
	query = query.Order(orderBy + " " + orderDir)

	if err := query.Preload("Category").Preload("Tags").
		Offset(pagination.Offset).Limit(pagination.PageSize).
		Find(&products).Error; err != nil {
		response.ServerError(c, "获取产品列表失败")
		return
	}

	response.Page(c, products, total, pagination.Page, pagination.PageSize)
}

// Detail 产品详情（公开）
func (h *ProductHandler) Detail(c *gin.Context) {
	slug := c.Param("slug")

	var product model.Product
	if err := database.DB.Preload("Category").Preload("Tags").
		Where("slug = ? AND status = ?", slug, model.StatusPublished).
		First(&product).Error; err != nil {
		response.NotFound(c, "产品不存在")
		return
	}

	// 增加浏览量
	database.DB.Model(&product).Update("view_count", product.ViewCount+1)

	response.Success(c, product)
}

// AdminList 产品列表（后台）
func (h *ProductHandler) AdminList(c *gin.Context) {
	pagination := utils.GetPagination(c)

	var products []model.Product
	var total int64

	query := database.DB.Model(&model.Product{})

	// 状态筛选
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	// 分类筛选
	if categoryID := c.Query("category_id"); categoryID != "" {
		query = query.Where("category_id = ?", categoryID)
	}

	// 搜索
	if keyword := c.Query("keyword"); keyword != "" {
		query = query.Where("name LIKE ? OR sku LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	query.Count(&total)

	if err := query.Preload("Category").
		Order("created_at DESC").
		Offset(pagination.Offset).Limit(pagination.PageSize).
		Find(&products).Error; err != nil {
		response.ServerError(c, "获取产品列表失败")
		return
	}

	response.Page(c, products, total, pagination.Page, pagination.PageSize)
}

// AdminDetail 获取产品详情（后台）
func (h *ProductHandler) AdminDetail(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var product model.Product
	if err := database.DB.Preload("Category").Preload("Tags").
		First(&product, id).Error; err != nil {
		response.NotFound(c, "产品不存在")
		return
	}

	response.Success(c, product)
}

// Create 创建产品
func (h *ProductHandler) Create(c *gin.Context) {
	var product model.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}

	// 自动生成slug
	if product.Slug == "" {
		product.Slug = utils.GenerateSlug(product.Name)
	}

	if err := database.DB.Create(&product).Error; err != nil {
		response.ServerError(c, "创建产品失败")
		return
	}

	response.Success(c, product)
}

// Update 更新产品
func (h *ProductHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var product model.Product
	if err := database.DB.First(&product, id).Error; err != nil {
		response.NotFound(c, "产品不存在")
		return
	}

	var req model.Product
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}

	updates := map[string]interface{}{
		"name":             req.Name,
		"slug":             req.Slug,
		"sku":              req.SKU,
		"short_desc":       req.ShortDesc,
		"description":      req.Description,
		"specifications":   req.Specifications,
		"images":           req.Images,
		"cover_image":      req.CoverImage,
		"category_id":      req.CategoryID,
		"status":           req.Status,
		"is_featured":      req.IsFeatured,
		"sort":             req.Sort,
		"meta_title":       req.MetaTitle,
		"meta_description": req.MetaDescription,
		"meta_keywords":    req.MetaKeywords,
	}

	if err := database.DB.Model(&product).Updates(updates).Error; err != nil {
		response.ServerError(c, "更新产品失败")
		return
	}

	// 更新标签
	if req.Tags != nil {
		database.DB.Model(&product).Association("Tags").Replace(req.Tags)
	}

	response.Success(c, product)
}

// Delete 删除产品
func (h *ProductHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	if err := database.DB.Delete(&model.Product{}, id).Error; err != nil {
		response.ServerError(c, "删除产品失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

// BatchDelete 批量删除
func (h *ProductHandler) BatchDelete(c *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}

	if err := database.DB.Delete(&model.Product{}, req.IDs).Error; err != nil {
		response.ServerError(c, "删除失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}
