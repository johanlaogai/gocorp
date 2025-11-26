package router

import (
	"b2b-website/internal/handler"
	"b2b-website/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter(r *gin.Engine) {
	// 中间件
	r.Use(middleware.CORS())

	// 处理器
	authHandler := handler.NewAuthHandler()
	productHandler := handler.NewProductHandler()
	articleHandler := handler.NewArticleHandler()
	categoryHandler := handler.NewCategoryHandler()
	tagHandler := handler.NewTagHandler()
	pageHandler := handler.NewPageHandler()
	faqHandler := handler.NewFAQHandler()
	reviewHandler := handler.NewReviewHandler()
	inquiryHandler := handler.NewInquiryHandler()
	bannerHandler := handler.NewBannerHandler()
	settingHandler := handler.NewSettingHandler()
	uploadHandler := handler.NewUploadHandler()

	// 公开API
	api := r.Group("/api")
	{
		// 产品
		api.GET("/products", productHandler.List)
		api.GET("/products/:slug", productHandler.Detail)

		// 文章
		api.GET("/articles", articleHandler.List)
		api.GET("/articles/:slug", articleHandler.Detail)

		// 分类
		api.GET("/categories", categoryHandler.List)
		api.GET("/categories/tree", categoryHandler.Tree)

		// 标签
		api.GET("/tags", tagHandler.List)

		// 页面
		api.GET("/pages/:slug", pageHandler.Detail)

		// FAQ
		api.GET("/faq", faqHandler.List)

		// 评价
		api.GET("/reviews", reviewHandler.List)

		// 咨询/留言
		api.POST("/inquiries", inquiryHandler.Create)

		// Banner
		api.GET("/banners", bannerHandler.List)

		// 设置
		api.GET("/settings", settingHandler.GetPublic)
	}

	// 认证API
	auth := r.Group("/api/auth")
	{
		auth.POST("/login", authHandler.Login)
	}

	// 管理后台API
	admin := r.Group("/api/admin")
	admin.Use(middleware.Auth())
	{
		// 个人信息
		admin.GET("/profile", authHandler.GetProfile)
		admin.PUT("/profile", authHandler.UpdateProfile)
		admin.PUT("/password", authHandler.ChangePassword)

		// 产品管理
		admin.GET("/products", productHandler.AdminList)
		admin.GET("/products/:id", productHandler.AdminDetail)
		admin.POST("/products", productHandler.Create)
		admin.PUT("/products/:id", productHandler.Update)
		admin.DELETE("/products/:id", productHandler.Delete)
		admin.POST("/products/batch-delete", productHandler.BatchDelete)

		// 文章管理
		admin.GET("/articles", articleHandler.AdminList)
		admin.GET("/articles/:id", articleHandler.AdminDetail)
		admin.POST("/articles", articleHandler.Create)
		admin.PUT("/articles/:id", articleHandler.Update)
		admin.DELETE("/articles/:id", articleHandler.Delete)

		// 分类管理
		admin.GET("/categories", categoryHandler.List)
		admin.POST("/categories", categoryHandler.Create)
		admin.PUT("/categories/:id", categoryHandler.Update)
		admin.DELETE("/categories/:id", categoryHandler.Delete)

		// 标签管理
		admin.GET("/tags", tagHandler.List)
		admin.POST("/tags", tagHandler.Create)
		admin.PUT("/tags/:id", tagHandler.Update)
		admin.DELETE("/tags/:id", tagHandler.Delete)

		// 页面管理
		admin.GET("/pages", pageHandler.AdminList)
		admin.POST("/pages", pageHandler.Create)
		admin.PUT("/pages/:id", pageHandler.Update)
		admin.DELETE("/pages/:id", pageHandler.Delete)

		// FAQ管理
		admin.GET("/faq", faqHandler.AdminList)
		admin.POST("/faq", faqHandler.Create)
		admin.PUT("/faq/:id", faqHandler.Update)
		admin.DELETE("/faq/:id", faqHandler.Delete)

		// 评价管理
		admin.GET("/reviews", reviewHandler.AdminList)
		admin.POST("/reviews", reviewHandler.Create)
		admin.PUT("/reviews/:id", reviewHandler.Update)
		admin.PUT("/reviews/:id/approve", reviewHandler.Approve)
		admin.DELETE("/reviews/:id", reviewHandler.Delete)

		// 咨询管理
		admin.GET("/inquiries", inquiryHandler.AdminList)
		admin.GET("/inquiries/:id", inquiryHandler.Detail)
		admin.PUT("/inquiries/:id", inquiryHandler.UpdateStatus)
		admin.DELETE("/inquiries/:id", inquiryHandler.Delete)
		admin.GET("/inquiries/export", inquiryHandler.Export)

		// Banner管理
		admin.GET("/banners", bannerHandler.AdminList)
		admin.POST("/banners", bannerHandler.Create)
		admin.PUT("/banners/:id", bannerHandler.Update)
		admin.DELETE("/banners/:id", bannerHandler.Delete)

		// 设置管理
		admin.GET("/settings/:group", settingHandler.GetByGroup)
		admin.PUT("/settings", settingHandler.Update)
		admin.POST("/settings", settingHandler.CreateOrUpdate)

		// 文件上传
		admin.POST("/upload", uploadHandler.Upload)
		admin.POST("/upload/multiple", uploadHandler.UploadMultiple)
		admin.DELETE("/upload", uploadHandler.Delete)
	}
}
