package k8s

import (
	"context"
	"ops-pilot/internal/dao"
	"ops-pilot/internal/model"
	"ops-pilot/pkg/k8s"
	"ops-pilot/pkg/response"

	"github.com/gin-gonic/gin"
)

// GetDeployments 获取Deployment列表
func GetDeployments(c *gin.Context) {
	clusterID := c.Param("id")
	namespace := c.Query("namespace")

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

	deployments, err := client.GetDeployments(namespace)
	if err != nil {
		response.ServerError(c, "获取Deployment失败: "+err.Error())
		return
	}

	response.Success(c, deployments)
}

// ScaleDeployment 扩缩容
func ScaleDeployment(c *gin.Context) {
	clusterID := c.Param("id")
	namespace := c.Param("ns")
	name := c.Param("name")

	var req struct {
		Replicas int32 `json:"replicas" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}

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

	if err := client.ScaleDeployment(namespace, name, req.Replicas); err != nil {
		response.ServerError(c, "扩缩容失败: "+err.Error())
		return
	}

	response.SuccessWithMessage(c, "扩缩容成功", nil)
}

// RestartDeployment 重启
func RestartDeployment(c *gin.Context) {
	clusterID := c.Param("id")
	namespace := c.Param("ns")
	name := c.Param("name")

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

	if err := client.RestartDeployment(namespace, name); err != nil {
		response.ServerError(c, "重启失败: "+err.Error())
		return
	}

	response.SuccessWithMessage(c, "重启指令已发送", nil)
}

// GetPods 获取Pod列表
func GetPods(c *gin.Context) {
	clusterID := c.Param("id")
	namespace := c.Query("namespace")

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

	pods, err := client.GetPods(namespace)
	if err != nil {
		response.ServerError(c, "获取Pod失败: "+err.Error())
		return
	}

	response.Success(c, pods)
}

// GetPodLogs 获取Pod日志
func GetPodLogs(c *gin.Context) {
	clusterID := c.Param("id")
	namespace := c.Param("ns")
	podName := c.Param("name")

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

	container := c.Query("container")
	logReq := client.GetPodLogs(namespace, podName, container)

	stream, err := logReq.Stream(context.Background())
	if err != nil {
		response.ServerError(c, "获取日志流失败: "+err.Error())
		return
	}
	defer stream.Close()

	buf := make([]byte, 2048)
	n, _ := stream.Read(buf)
	if n > 0 {
		c.String(200, string(buf[:n]))
	} else {
		response.Success(c, "")
	}
}

// GetServices 获取Service列表
func GetServices(c *gin.Context) {
	clusterID := c.Param("id")
	namespace := c.Query("namespace")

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

	services, err := client.GetServices(namespace)
	if err != nil {
		response.ServerError(c, "获取Service失败: "+err.Error())
		return
	}

	response.Success(c, services)
}

// GetNodes 获取Node列表
func GetNodes(c *gin.Context) {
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

	nodes, err := client.GetNodes()
	if err != nil {
		response.ServerError(c, "获取Node失败: "+err.Error())
		return
	}

	response.Success(c, nodes)
}
