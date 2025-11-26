package handler

import (
	"strconv"
	"time"

	"b2b-website/internal/model"
	"b2b-website/pkg/database"
	"b2b-website/pkg/response"
	"b2b-website/pkg/utils"

	"github.com/gin-gonic/gin"
)

type ArticleHandler struct{}

func NewArticleHandler() *ArticleHandler {
	return &ArticleHandler{}
}

// List 文章列表（公开）
func (h *ArticleHandler) List(c *gin.Context) {
	pagination := utils.GetPagination(c)

	var articles []model.Article
	var total int64

	query := database.DB.Model(&model.Article{}).Where("status = ?", model.StatusPublished)

	// 分类筛选
	if categoryID := c.Query("category_id"); categoryID != "" {
		query = query.Where("category_id = ?", categoryID)
	}

	// 搜索
	if keyword := c.Query("keyword"); keyword != "" {
		query = query.Where("title LIKE ? OR excerpt LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	// 是否精选
	if featured := c.Query("featured"); featured == "true" {
		query = query.Where("is_featured = ?", true)
	}

	query.Count(&total)

	if err := query.Preload("Category").Preload("Author").
		Select("id, title, slug, excerpt, cover_image, category_id, author_id, view_count, published_at, created_at").
		Order("published_at DESC").
		Offset(pagination.Offset).Limit(pagination.PageSize).
		Find(&articles).Error; err != nil {
		response.ServerError(c, "获取文章列表失败")
		return
	}

	response.Page(c, articles, total, pagination.Page, pagination.PageSize)
}

// Detail 文章详情（公开）
func (h *ArticleHandler) Detail(c *gin.Context) {
	slug := c.Param("slug")

	var article model.Article
	if err := database.DB.Preload("Category").Preload("Author").Preload("Tags").
		Where("slug = ? AND status = ?", slug, model.StatusPublished).
		First(&article).Error; err != nil {
		response.NotFound(c, "文章不存在")
		return
	}

	// 增加浏览量
	database.DB.Model(&article).Update("view_count", article.ViewCount+1)

	response.Success(c, article)
}

// AdminList 文章列表（后台）
func (h *ArticleHandler) AdminList(c *gin.Context) {
	pagination := utils.GetPagination(c)

	var articles []model.Article
	var total int64

	query := database.DB.Model(&model.Article{})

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
		query = query.Where("title LIKE ?", "%"+keyword+"%")
	}

	query.Count(&total)

	if err := query.Preload("Category").Preload("Author").
		Order("created_at DESC").
		Offset(pagination.Offset).Limit(pagination.PageSize).
		Find(&articles).Error; err != nil {
		response.ServerError(c, "获取文章列表失败")
		return
	}

	response.Page(c, articles, total, pagination.Page, pagination.PageSize)
}

// AdminDetail 获取文章详情（后台）
func (h *ArticleHandler) AdminDetail(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var article model.Article
	if err := database.DB.Preload("Category").Preload("Tags").Preload("Author").
		First(&article, id).Error; err != nil {
		response.NotFound(c, "文章不存在")
		return
	}

	response.Success(c, article)
}

// Create 创建文章
func (h *ArticleHandler) Create(c *gin.Context) {
	var article model.Article
	if err := c.ShouldBindJSON(&article); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}

	// 自动生成slug
	if article.Slug == "" {
		article.Slug = utils.GenerateSlug(article.Title)
	}

	// 设置作者
	userID, _ := c.Get("user_id")
	article.AuthorID = userID.(uint)

	// 如果发布，设置发布时间
	if article.Status == model.StatusPublished && article.PublishedAt == nil {
		now := time.Now()
		article.PublishedAt = &now
	}

	if err := database.DB.Create(&article).Error; err != nil {
		response.ServerError(c, "创建文章失败")
		return
	}

	response.Success(c, article)
}

// Update 更新文章
func (h *ArticleHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var article model.Article
	if err := database.DB.First(&article, id).Error; err != nil {
		response.NotFound(c, "文章不存在")
		return
	}

	var req model.Article
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}

	// 如果从草稿变为发布，设置发布时间
	if article.Status != model.StatusPublished && req.Status == model.StatusPublished {
		now := time.Now()
		req.PublishedAt = &now
	}

	updates := map[string]interface{}{
		"title":            req.Title,
		"slug":             req.Slug,
		"excerpt":          req.Excerpt,
		"content":          req.Content,
		"cover_image":      req.CoverImage,
		"category_id":      req.CategoryID,
		"status":           req.Status,
		"is_featured":      req.IsFeatured,
		"published_at":     req.PublishedAt,
		"meta_title":       req.MetaTitle,
		"meta_description": req.MetaDescription,
		"meta_keywords":    req.MetaKeywords,
	}

	if err := database.DB.Model(&article).Updates(updates).Error; err != nil {
		response.ServerError(c, "更新文章失败")
		return
	}

	// 更新标签
	if req.Tags != nil {
		database.DB.Model(&article).Association("Tags").Replace(req.Tags)
	}

	response.Success(c, article)
}

// Delete 删除文章
func (h *ArticleHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	if err := database.DB.Delete(&model.Article{}, id).Error; err != nil {
		response.ServerError(c, "删除文章失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}
