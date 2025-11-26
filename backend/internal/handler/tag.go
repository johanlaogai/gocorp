package handler

import (
	"strconv"

	"b2b-website/internal/model"
	"b2b-website/pkg/database"
	"b2b-website/pkg/response"
	"b2b-website/pkg/utils"

	"github.com/gin-gonic/gin"
)

type TagHandler struct{}

func NewTagHandler() *TagHandler {
	return &TagHandler{}
}

// List 标签列表
func (h *TagHandler) List(c *gin.Context) {
	var tags []model.Tag
	if err := database.DB.Order("name ASC").Find(&tags).Error; err != nil {
		response.ServerError(c, "获取标签列表失败")
		return
	}

	response.Success(c, tags)
}

// Create 创建标签
func (h *TagHandler) Create(c *gin.Context) {
	var tag model.Tag
	if err := c.ShouldBindJSON(&tag); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}

	if tag.Slug == "" {
		tag.Slug = utils.GenerateSlug(tag.Name)
	}

	if err := database.DB.Create(&tag).Error; err != nil {
		response.ServerError(c, "创建标签失败")
		return
	}

	response.Success(c, tag)
}

// Update 更新标签
func (h *TagHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var tag model.Tag
	if err := database.DB.First(&tag, id).Error; err != nil {
		response.NotFound(c, "标签不存在")
		return
	}

	var req model.Tag
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}

	updates := map[string]interface{}{
		"name": req.Name,
		"slug": req.Slug,
	}

	if err := database.DB.Model(&tag).Updates(updates).Error; err != nil {
		response.ServerError(c, "更新标签失败")
		return
	}

	response.Success(c, tag)
}

// Delete 删除标签
func (h *TagHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	if err := database.DB.Delete(&model.Tag{}, id).Error; err != nil {
		response.ServerError(c, "删除标签失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}
