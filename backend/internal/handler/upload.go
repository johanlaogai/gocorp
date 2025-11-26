package handler

import (
	"b2b-website/internal/config"
	"b2b-website/pkg/response"
	"b2b-website/pkg/storage"

	"github.com/gin-gonic/gin"
)

type UploadHandler struct{}

func NewUploadHandler() *UploadHandler {
	return &UploadHandler{}
}

// Upload 单文件上传
func (h *UploadHandler) Upload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		response.BadRequest(c, "请选择文件")
		return
	}

	// 限制文件大小 (10MB)
	if file.Size > 10*1024*1024 {
		response.BadRequest(c, "文件大小不能超过10MB")
		return
	}

	folder := c.DefaultPostForm("folder", "uploads")

	filename, err := storage.UploadFile(file, folder)
	if err != nil {
		response.ServerError(c, "上传失败: "+err.Error())
		return
	}

	url := storage.GetFileURL(filename, &config.AppConfig.MinIO)

	response.Success(c, gin.H{
		"filename": filename,
		"url":      url,
		"size":     file.Size,
	})
}

// UploadMultiple 多文件上传
func (h *UploadHandler) UploadMultiple(c *gin.Context) {
	form, err := c.MultipartForm()
	if err != nil {
		response.BadRequest(c, "请选择文件")
		return
	}

	files := form.File["files"]
	folder := c.DefaultPostForm("folder", "uploads")

	var results []gin.H

	for _, file := range files {
		// 限制单个文件大小
		if file.Size > 10*1024*1024 {
			continue
		}

		filename, err := storage.UploadFile(file, folder)
		if err != nil {
			continue
		}

		url := storage.GetFileURL(filename, &config.AppConfig.MinIO)
		results = append(results, gin.H{
			"filename": filename,
			"url":      url,
			"size":     file.Size,
		})
	}

	response.Success(c, results)
}

// Delete 删除文件
func (h *UploadHandler) Delete(c *gin.Context) {
	var req struct {
		Filename string `json:"filename" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}

	if err := storage.DeleteFile(req.Filename); err != nil {
		response.ServerError(c, "删除失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}
