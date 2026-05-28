package router

import (
	"ops-pilot/internal/handler"
	k8sHandler "ops-pilot/internal/handler/k8s"
	jenkinsHandler "ops-pilot/internal/handler/jenkins"
	monitorHandler "ops-pilot/internal/handler/monitor"
	logHandler "ops-pilot/internal/handler/log"
	"ops-pilot/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.New()

	// 全局中间件
	r.Use(middleware.CORS())
	r.Use(middleware.RequestLogger())
	r.Use(gin.Recovery())

	// API v1
	v1 := r.Group("/api/v1")

	// 认证相关（无需JWT）
	auth := v1.Group("/auth")
	{
		auth.POST("/login", handler.Login)
	}

	// 需要认证的路由
	authRequired := v1.Group("")
	authRequired.Use(middleware.JWTAuth())
	{
		// 认证信息
		authRequired.GET("/auth/info", handler.GetUserInfo)
		authRequired.POST("/auth/logout", handler.Logout)

		// 用户管理
		authRequired.GET("/users", handler.GetUserList)
		authRequired.POST("/users", handler.CreateUser)
		authRequired.PUT("/users/:id", handler.UpdateUser)
		authRequired.DELETE("/users/:id", handler.DeleteUser)

		// 角色管理
		authRequired.GET("/roles", handler.GetRoleList)

		// 菜单管理
		authRequired.GET("/menus", handler.GetMenuList)

		// K8s集群管理
		authRequired.GET("/k8s/clusters", k8sHandler.GetClusters)
		authRequired.POST("/k8s/clusters", k8sHandler.AddCluster)
		authRequired.DELETE("/k8s/clusters/:id", k8sHandler.DeleteCluster)

		// K8s资源管理
		authRequired.GET("/k8s/clusters/:id/namespaces", k8sHandler.GetNamespaces)
		authRequired.GET("/k8s/clusters/:id/deployments", k8sHandler.GetDeployments)
		authRequired.PUT("/k8s/clusters/:id/deployments/:ns/:name/scale", k8sHandler.ScaleDeployment)
		authRequired.PUT("/k8s/clusters/:id/deployments/:ns/:name/restart", k8sHandler.RestartDeployment)
		authRequired.GET("/k8s/clusters/:id/pods", k8sHandler.GetPods)
		authRequired.GET("/k8s/clusters/:id/pods/:ns/:name/logs", k8sHandler.GetPodLogs)
		authRequired.GET("/k8s/clusters/:id/services", k8sHandler.GetServices)
		authRequired.GET("/k8s/clusters/:id/nodes", k8sHandler.GetNodes)

		// Jenkins管理
		authRequired.GET("/jenkins/configs", jenkinsHandler.GetConfigs)
		authRequired.POST("/jenkins/configs", jenkinsHandler.AddConfig)
		authRequired.GET("/jenkins/:id/jobs", jenkinsHandler.GetJobs)
		authRequired.GET("/jenkins/:id/jobs/:jobName", jenkinsHandler.GetJobDetail)
		authRequired.POST("/jenkins/:id/jobs/:jobName/build", jenkinsHandler.BuildJob)
		authRequired.GET("/jenkins/:id/jobs/:jobName/builds", jenkinsHandler.GetBuildHistory)

		// 监控告警
		authRequired.GET("/monitor/alert-rules", monitorHandler.GetAlertRules)
		authRequired.POST("/monitor/alert-rules", monitorHandler.CreateAlertRule)
		authRequired.PUT("/monitor/alert-rules/:id", monitorHandler.UpdateAlertRule)
		authRequired.DELETE("/monitor/alert-rules/:id", monitorHandler.DeleteAlertRule)
		authRequired.GET("/monitor/alerts", monitorHandler.GetAlertHistories)
		authRequired.GET("/monitor/metrics", monitorHandler.QueryPrometheus)

		// 日志查询
		authRequired.POST("/logs/query", logHandler.QueryLogs)
		authRequired.GET("/logs/stream", logHandler.StreamLogs)
	}

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	return r
}
