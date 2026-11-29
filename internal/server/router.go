package server

import (
	"net/http"
	"path/filepath"
	"strings"

	"github.com/KyleBing/portal-go/internal/applecatalog"
	"github.com/KyleBing/portal-go/internal/bankcard"
	"github.com/KyleBing/portal-go/internal/bill"
	"github.com/KyleBing/portal-go/internal/billimport"
	"github.com/KyleBing/portal-go/internal/category"
	"github.com/KyleBing/portal-go/internal/diary"
	"github.com/KyleBing/portal-go/internal/file"
	"github.com/KyleBing/portal-go/internal/imageqiniu"
	initdb "github.com/KyleBing/portal-go/internal/init"
	"github.com/KyleBing/portal-go/internal/invitation"
	"github.com/KyleBing/portal-go/internal/mappointer"
	"github.com/KyleBing/portal-go/internal/maproute"
	"github.com/KyleBing/portal-go/internal/passwordvault"
	"github.com/KyleBing/portal-go/internal/payqr"
	"github.com/KyleBing/portal-go/internal/qr"
	"github.com/KyleBing/portal-go/internal/regapply"
	"github.com/KyleBing/portal-go/internal/screenplay"
	"github.com/KyleBing/portal-go/internal/setup"
	"github.com/KyleBing/portal-go/internal/starvenew"
	"github.com/KyleBing/portal-go/internal/statistic"
	"github.com/KyleBing/portal-go/internal/systemconfig"
	"github.com/KyleBing/portal-go/internal/thumbsup"
	"github.com/KyleBing/portal-go/internal/user"
	"github.com/KyleBing/portal-go/internal/userconfig"
	"github.com/KyleBing/portal-go/internal/weather"
	"github.com/gin-gonic/gin"
)

// New 构建 gin 引擎并注册所有模块的路由
func New() *gin.Engine {
	// setup 的初始化回调（避免包循环）
	setup.InitFn = initdb.HandleInitJSON

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.MaxMultipartMemory = 50 << 20 // 50 MiB
	// 避免尾斜杠 301 把 POST 变成 GET
	r.RedirectTrailingSlash = false
	r.RedirectFixedPath = false
	_ = r.SetTrustedProxies([]string{"127.0.0.1", "::1"})

	// 健康检查 / 首页
	r.GET("/", healthHandler)

	// 静态资源：前端管理后台（hashed assets 长期缓存）
	r.Use(managerCacheHeaders())
	r.Static("/manager", filepath.Join(setup.ProjectRoot(), "web", "manager", "dist"))

	// 在根路径与 /portal 前缀下分别注册所有模块
	registerAll(&r.RouterGroup)
	portal := r.Group("/portal")
	portal.GET("/", healthHandler)
	registerAll(portal)

	return r
}

// managerCacheHeaders sets long-lived cache for hashed manager assets only.
func managerCacheHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if strings.HasPrefix(path, "/manager/assets/") {
			c.Header("Cache-Control", "public, max-age=31536000, immutable")
		} else if path == "/manager/" || path == "/manager/index.html" || strings.HasPrefix(path, "/manager/") && !strings.Contains(path[len("/manager/"):], "/") {
			// index.html / 入口不缓存，保证发版后立刻生效
			c.Header("Cache-Control", "no-cache")
		}
		c.Next()
	}
}

func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Portal API is running",
		"title":   "Portal for Diary",
	})
}

// registerAll 在给定的路由组下注册所有业务模块
func registerAll(rg *gin.RouterGroup) {
	user.Register(rg.Group("/user"))
	initdb.Register(rg.Group("/init"))
	setup.Register(rg.Group("/setup"))
	systemconfig.Register(rg.Group("/system-config"))
	payqr.Register(rg.Group("/registration-pay-qr"))
	userconfig.Register(rg.Group("/user-config"))
	invitation.Register(rg.Group("/invitation"))
	regapply.Register(rg.Group("/registration-application"))

	qr.RegisterFront(rg.Group("/qr-front"))
	qr.RegisterManager(rg.Group("/qr-manager"))

	maproute.Register(rg.Group("/map-route"))
	mappointer.Register(rg.Group("/map-pointer"))

	statistic.Register(rg.Group("/statistic"))

	diary.Register(rg.Group("/diary"))
	applecatalog.Register(rg.Group("/apple-catalog"))
	category.Register(rg.Group("/diary-category"))
	bankcard.Register(rg.Group("/bank-card"))
	passwordvault.Register(rg.Group("/password-vault"))
	screenplay.Register(rg.Group("/screenplay"))
	bill.Register(rg.Group("/bill"))
	billimport.Register(rg.Group("/bill-import"))

	thumbsup.Register(rg.Group("/thumbs-up"))
	file.Register(rg.Group("/file-manager"))
	imageqiniu.Register(rg.Group("/image-qiniu"))

	// 经典 /starve 库已下线，仅保留 starve-new
	starvenew.Register(rg.Group("/starve-new"))

	// 和风天气代理：官方路径 /v7 /geo /weather/v1 … + 短别名 /weather/*
	weather.Register(rg)
}
