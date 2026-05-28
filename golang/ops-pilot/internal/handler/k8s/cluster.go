package k8s

import (
	"ops-pilot/internal/dao"
	"ops-pilot/internal/model"
	"ops-pilot/pkg/k8s"
	"ops-pilot/pkg/response"

	"github.com/gin-gonic/gin"
)

// GetClusters 获取集群列表
func GetClusters(c *gin.Context) {
	var clusters []model.K8sCluster
	dao.DB.Find(&clusters)

	var result []gin.H
	for _, cluster := range clusters {
		result = append(result, gin.H{
			"id":          cluster.ID,
			"name":        cluster.Name,
			"alias":       cluster.Alias,
			"api_server":  cluster.APIServer,
			"version":     cluster.Version,
			"status":      cluster.Status,
			"description": cluster.Description,
		})
	}

	response.Success(c, result)
}

// AddCluster 添加集群
func AddCluster(c *gin.Context) {
	var req struct {
		Name        string `json:"name" binding:"required"`
		Alias       string `json:"alias"`
		KubeConfig  string `json:"kubeconfig"`
		APIServer   string `json:"api_server"`
		Token       string `json:"token"`
		CACert      string `json:"ca_cert"`
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	cluster := model.K8sCluster{
		Name:        req.Name,
		Alias:       req.Alias,
		KubeConfig:  req.KubeConfig,
		APIServer:   req.APIServer,
		Token:       req.Token,
		CACert:      req.CACert,
		Description: req.Description,
	}

	// 测试连接并获取版本
	if req.KubeConfig != "" || (req.APIServer != "" && req.Token != "") {
		client, err := k8s.GetClient(&cluster)
		if err != nil {
			response.Fail(c, "连接集群失败: "+err.Error())
			return
		}
		version, err := client.GetServerVersion()
		if err == nil {
			cluster.Version = version
		}
	}

	if err := dao.DB.Create(&cluster).Error; err != nil {
		response.ServerError(c, "创建集群失败")
		return
	}

	response.Success(c, gin.H{"id": cluster.ID})
}

// DeleteCluster 删除集群
func DeleteCluster(c *gin.Context) {
	clusterID := c.Param("id")
	dao.DB.Delete(&model.K8sCluster{}, clusterID)
	response.Success(c, nil)
}

// GetNamespaces 获取Namespace列表
func GetNamespaces(c *gin.Context) {
	clusterID := c.Param("id")

	var cluster model.K8sCluster
	if err := dao.DB.First(&cluster, clusterID).Error; err != nil {
		response.NotFound(c, "集群不存在")
		return
	}

	client, err := k8s.GetClient(&cluster)
	if err != nil {
		response.ServerError(c, "连接集群失败: "+err.Error())
		return
	}

	namespaces, err := client.GetNamespaces()
	if err != nil {
		response.ServerError(c, "获取Namespace失败: "+err.Error())
		return
	}

	response.Success(c, namespaces)
}
