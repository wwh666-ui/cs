package jenkins

import (
	"ops-pilot/internal/dao"
	"ops-pilot/internal/model"
	"ops-pilot/pkg/jenkins"
	"ops-pilot/pkg/response"

	"github.com/gin-gonic/gin"
)

// GetConfigs 获取Jenkins配置列表
func GetConfigs(c *gin.Context) {
	var configs []model.JenkinsConfig
	dao.DB.Find(&configs)

	var result []gin.H
	for _, cfg := range configs {
		result = append(result, gin.H{
			"id":          cfg.ID,
			"name":        cfg.Name,
			"url":         cfg.URL,
			"username":    cfg.Username,
			"description": cfg.Description,
			"status":      cfg.Status,
		})
	}

	response.Success(c, result)
}

// AddConfig 添加Jenkins配置
func AddConfig(c *gin.Context) {
	var req struct {
		Name        string `json:"name" binding:"required"`
		URL         string `json:"url" binding:"required"`
		Username    string `json:"username"`
		APIToken    string `json:"api_token"`
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 测试连接
	_, err := jenkins.NewClient(req.URL, req.Username, req.APIToken)
	if err != nil {
		response.Fail(c, "连接Jenkins失败: "+err.Error())
		return
	}

	cfg := model.JenkinsConfig{
		Name:        req.Name,
		URL:         req.URL,
		Username:    req.Username,
		APIToken:    req.APIToken,
		Description: req.Description,
	}

	if err := dao.DB.Create(&cfg).Error; err != nil {
		response.ServerError(c, "创建配置失败")
		return
	}

	response.Success(c, gin.H{"id": cfg.ID})
}

// GetJobs 获取Job列表
func GetJobs(c *gin.Context) {
	configID := c.Param("id")

	var cfg model.JenkinsConfig
	if err := dao.DB.First(&cfg, configID).Error; err != nil {
		response.NotFound(c, "配置不存在")
		return
	}

	client, err := jenkins.NewClient(cfg.URL, cfg.Username, cfg.APIToken)
	if err != nil {
		response.ServerError(c, "连接Jenkins失败: "+err.Error())
		return
	}

	jobs, err := client.GetJobs()
	if err != nil {
		response.ServerError(c, "获取Job失败: "+err.Error())
		return
	}

	response.Success(c, jobs)
}

// GetJobDetail 获取Job详情
func GetJobDetail(c *gin.Context) {
	configID := c.Param("id")
	jobName := c.Param("jobName")

	var cfg model.JenkinsConfig
	if err := dao.DB.First(&cfg, configID).Error; err != nil {
		response.NotFound(c, "配置不存在")
		return
	}

	client, err := jenkins.NewClient(cfg.URL, cfg.Username, cfg.APIToken)
	if err != nil {
		response.ServerError(c, "连接Jenkins失败: "+err.Error())
		return
	}

	job, err := client.GetJob(jobName)
	if err != nil {
		response.ServerError(c, "获取Job详情失败: "+err.Error())
		return
	}

	response.Success(c, job)
}

// BuildJob 触发构建
func BuildJob(c *gin.Context) {
	configID := c.Param("id")
	jobName := c.Param("jobName")

	var cfg model.JenkinsConfig
	if err := dao.DB.First(&cfg, configID).Error; err != nil {
		response.NotFound(c, "配置不存在")
		return
	}

	client, err := jenkins.NewClient(cfg.URL, cfg.Username, cfg.APIToken)
	if err != nil {
		response.ServerError(c, "连接Jenkins失败: "+err.Error())
		return
	}

	if err := client.BuildJob(jobName); err != nil {
		response.ServerError(c, "触发构建失败: "+err.Error())
		return
	}

	response.SuccessWithMessage(c, "构建已触发", nil)
}

// GetBuildHistory 获取构建历史
func GetBuildHistory(c *gin.Context) {
	configID := c.Param("id")
	jobName := c.Param("jobName")

	var cfg model.JenkinsConfig
	if err := dao.DB.First(&cfg, configID).Error; err != nil {
		response.NotFound(c, "配置不存在")
		return
	}

	client, err := jenkins.NewClient(cfg.URL, cfg.Username, cfg.APIToken)
	if err != nil {
		response.ServerError(c, "连接Jenkins失败: "+err.Error())
		return
	}

	builds, err := client.GetBuildHistory(jobName)
	if err != nil {
		response.ServerError(c, "获取构建历史失败: "+err.Error())
		return
	}

	response.Success(c, builds)
}
