package handler

import (
	"strconv"

	"b2b-website/internal/model"
	"b2b-website/pkg/database"
	"b2b-website/pkg/response"
	"b2b-website/pkg/utils"

	"github.com/gin-gonic/gin"
)

type CategoryHandler struct{}

func NewCategoryHandler() *CategoryHandler {
	return &CategoryHandler{}
}

// List 分类列表
func (h *CategoryHandler) List(c *gin.Context) {
	categoryType := c.Query("type") // product, article

	var categories []model.Category
	query := database.DB.Model(&model.Category{})

	if categoryType != "" {
		query = query.Where("type = ?", categoryType)
	}

	if err := query.Preload("Children").
		Where("parent_id IS NULL").
		Order("sort ASC").
		Find(&categories).Error; err != nil {
		response.ServerError(c, "获取分类列表失败")
		return
	}

	response.Success(c, categories)
}

// Tree 分类树
func (h *CategoryHandler) Tree(c *gin.Context) {
	categoryType := c.Query("type")

	var categories []model.Category
	query := database.DB.Model(&model.Category{})

	if categoryType != "" {
		query = query.Where("type = ?", categoryType)
	}

	if err := query.Order("sort ASC").Find(&categories).Error; err != nil {
		response.ServerError(c, "获取分类失败")
		return
	}

	// 构建树形结构
	tree := buildCategoryTree(categories, nil)
	response.Success(c, tree)
}

// buildCategoryTree 递归构建分类树
func buildCategoryTree(categories []model.Category, parentID *uint) []model.Category {
	var tree []model.Category
	for _, cat := range categories {
		if (parentID == nil && cat.ParentID == nil) ||
			(parentID != nil && cat.ParentID != nil && *cat.ParentID == *parentID) {
			cat.Children = buildCategoryTree(categories, &cat.ID)
			tree = append(tree, cat)
		}
	}
	return tree
}

// Create 创建分类
func (h *CategoryHandler) Create(c *gin.Context) {
	var category model.Category
	if err := c.ShouldBindJSON(&category); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}

	if category.Slug == "" {
		category.Slug = utils.GenerateSlug(category.Name)
	}

	if err := database.DB.Create(&category).Error; err != nil {
		response.ServerError(c, "创建分类失败")
		return
	}

	response.Success(c, category)
}

// Update 更新分类
func (h *CategoryHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var category model.Category
	if err := database.DB.First(&category, id).Error; err != nil {
		response.NotFound(c, "分类不存在")
		return
	}

	var req model.Category
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}

	updates := map[string]interface{}{
		"name":        req.Name,
		"slug":        req.Slug,
		"description": req.Description,
		"image":       req.Image,
		"parent_id":   req.ParentID,
		"sort":        req.Sort,
	}

	if err := database.DB.Model(&category).Updates(updates).Error; err != nil {
		response.ServerError(c, "更新分类失败")
		return
	}

	response.Success(c, category)
}

// Delete 删除分类
func (h *CategoryHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	// 检查是否有子分类
	var count int64
	database.DB.Model(&model.Category{}).Where("parent_id = ?", id).Count(&count)
	if count > 0 {
		response.Error(c, 400, "请先删除子分类")
		return
	}

	// 检查是否有产品使用此分类
	database.DB.Model(&model.Product{}).Where("category_id = ?", id).Count(&count)
	if count > 0 {
		response.Error(c, 400, "该分类下有产品，无法删除")
		return
	}

	// 检查是否有文章使用此分类
	database.DB.Model(&model.Article{}).Where("category_id = ?", id).Count(&count)
	if count > 0 {
		response.Error(c, 400, "该分类下有文章，无法删除")
		return
	}

	if err := database.DB.Delete(&model.Category{}, id).Error; err != nil {
		response.ServerError(c, "删除分类失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}
