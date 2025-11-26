package handler

import (
	"b2b-website/internal/model"
	"b2b-website/pkg/database"
	"b2b-website/pkg/response"

	"github.com/gin-gonic/gin"
)

type SettingHandler struct{}

func NewSettingHandler() *SettingHandler {
	return &SettingHandler{}
}

// GetPublic 获取公开设置
func (h *SettingHandler) GetPublic(c *gin.Context) {
	var settings []model.Setting
	if err := database.DB.Find(&settings).Error; err != nil {
		response.ServerError(c, "获取设置失败")
		return
	}

	// 转换为map
	result := make(map[string]string)
	for _, s := range settings {
		result[s.Key] = s.Value
	}

	response.Success(c, result)
}

// GetByGroup 按分组获取设置
func (h *SettingHandler) GetByGroup(c *gin.Context) {
	group := c.Param("group")

	var settings []model.Setting
	if err := database.DB.Where("group_name = ?", group).Find(&settings).Error; err != nil {
		response.ServerError(c, "获取设置失败")
		return
	}

	response.Success(c, settings)
}

// Update 更新设置
func (h *SettingHandler) Update(c *gin.Context) {
	var req map[string]string
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}

	for key, value := range req {
		database.DB.Model(&model.Setting{}).Where("key = ?", key).Update("value", value)
	}

	response.SuccessWithMessage(c, "更新成功", nil)
}

// CreateOrUpdate 创建或更新设置
func (h *SettingHandler) CreateOrUpdate(c *gin.Context) {
	var req model.Setting
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}

	var existing model.Setting
	result := database.DB.Where("key = ?", req.Key).First(&existing)

	if result.RowsAffected == 0 {
		// 创建
		if err := database.DB.Create(&req).Error; err != nil {
			response.ServerError(c, "创建失败")
			return
		}
	} else {
		// 更新
		if err := database.DB.Model(&existing).Updates(map[string]interface{}{
			"value": req.Value,
			"type":  req.Type,
			"group": req.Group,
		}).Error; err != nil {
			response.ServerError(c, "更新失败")
			return
		}
	}

	response.SuccessWithMessage(c, "保存成功", nil)
}
