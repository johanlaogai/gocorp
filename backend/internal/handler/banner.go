package handler

import (
	"strconv"

	"b2b-website/internal/model"
	"b2b-website/pkg/database"
	"b2b-website/pkg/response"
	"b2b-website/pkg/utils"

	"github.com/gin-gonic/gin"
)

type BannerHandler struct{}

func NewBannerHandler() *BannerHandler {
	return &BannerHandler{}
}

// List Banner列表（公开）
func (h *BannerHandler) List(c *gin.Context) {
	position := c.DefaultQuery("position", "home")

	var banners []model.Banner
	if err := database.DB.Where("position = ? AND is_active = ?", position, true).
		Order("sort ASC").Find(&banners).Error; err != nil {
		response.ServerError(c, "获取Banner列表失败")
		return
	}

	response.Success(c, banners)
}

// AdminList Banner列表（后台）
func (h *BannerHandler) AdminList(c *gin.Context) {
	pagination := utils.GetPagination(c)

	var banners []model.Banner
	var total int64

	query := database.DB.Model(&model.Banner{})

	if position := c.Query("position"); position != "" {
		query = query.Where("position = ?", position)
	}

	query.Count(&total)

	if err := query.Order("sort ASC").
		Offset(pagination.Offset).Limit(pagination.PageSize).
		Find(&banners).Error; err != nil {
		response.ServerError(c, "获取Banner列表失败")
		return
	}

	response.Page(c, banners, total, pagination.Page, pagination.PageSize)
}

// Create 创建Banner
func (h *BannerHandler) Create(c *gin.Context) {
	var banner model.Banner
	if err := c.ShouldBindJSON(&banner); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}

	if err := database.DB.Create(&banner).Error; err != nil {
		response.ServerError(c, "创建Banner失败")
		return
	}

	response.Success(c, banner)
}

// Update 更新Banner
func (h *BannerHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var banner model.Banner
	if err := database.DB.First(&banner, id).Error; err != nil {
		response.NotFound(c, "Banner不存在")
		return
	}

	var req model.Banner
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}

	updates := map[string]interface{}{
		"title":        req.Title,
		"subtitle":     req.Subtitle,
		"image":        req.Image,
		"mobile_image": req.MobileImage,
		"link":         req.Link,
		"position":     req.Position,
		"sort":         req.Sort,
		"is_active":    req.IsActive,
	}

	if err := database.DB.Model(&banner).Updates(updates).Error; err != nil {
		response.ServerError(c, "更新Banner失败")
		return
	}

	response.Success(c, banner)
}

// Delete 删除Banner
func (h *BannerHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	if err := database.DB.Delete(&model.Banner{}, id).Error; err != nil {
		response.ServerError(c, "删除Banner失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}
