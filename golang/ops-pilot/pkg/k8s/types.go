package k8s

import (
	"context"
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// GetNamespaces 获取Namespace列表
func (c *Client) GetNamespaces() ([]gin.H, error) {
	namespaces, err := c.Clientset.CoreV1().Namespaces().List(context.Background(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var result []gin.H
	for _, ns := range namespaces.Items {
		result = append(result, gin.H{
			"name":       ns.Name,
			"status":     ns.Status.Phase,
			"created_at": ns.CreationTimestamp,
		})
	}
	return result, nil
}

// GetDeployments 获取Deployment列表
func (c *Client) GetDeployments(namespace string) ([]gin.H, error) {
	deployments, err := c.Clientset.AppsV1().Deployments(namespace).List(context.Background(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var result []gin.H
	for _, d := range deployments.Items {
		result = append(result, gin.H{
			"name":              d.Name,
			"namespace":         d.Namespace,
			"replicas":          d.Status.Replicas,
			"ready_replicas":    d.Status.ReadyReplicas,
			"updated_replicas":  d.Status.UpdatedReplicas,
			"image":             getContainerImage(d.Spec.Template.Spec.Containers),
			"created_at":        d.CreationTimestamp,
		})
	}
	return result, nil
}

// GetPods 获取Pod列表
func (c *Client) GetPods(namespace string) ([]gin.H, error) {
	pods, err := c.Clientset.CoreV1().Pods(namespace).List(context.Background(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var result []gin.H
	for _, p := range pods.Items {
		result = append(result, gin.H{
			"name":       p.Name,
			"namespace":  p.Namespace,
			"status":     p.Status.Phase,
			"pod_ip":     p.Status.PodIP,
			"host_ip":    p.Status.HostIP,
			"node_name":  p.Spec.NodeName,
			"created_at": p.CreationTimestamp,
		})
	}
	return result, nil
}

// GetServices 获取Service列表
func (c *Client) GetServices(namespace string) ([]gin.H, error) {
	services, err := c.Clientset.CoreV1().Services(namespace).List(context.Background(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var result []gin.H
	for _, s := range services.Items {
		result = append(result, gin.H{
			"name":       s.Name,
			"namespace":  s.Namespace,
			"type":       s.Spec.Type,
			"cluster_ip": s.Spec.ClusterIP,
			"ports":      formatPorts(s.Spec.Ports),
		})
	}
	return result, nil
}

// GetNodes 获取Node列表
func (c *Client) GetNodes() ([]gin.H, error) {
	nodes, err := c.Clientset.CoreV1().Nodes().List(context.Background(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var result []gin.H
	for _, n := range nodes.Items {
		result = append(result, gin.H{
			"name":        n.Name,
			"status":      getNodeStatus(n.Status.Conditions),
			"roles":       getNodeRoles(n.Labels),
			"kubelet":     n.Status.NodeInfo.KubeletVersion,
			"addresses":   formatAddresses(n.Status.Addresses),
		})
	}
	return result, nil
}

// GetPodLogs 获取Pod日志 (流式)
func (c *Client) GetPodLogs(namespace, podName, container string) *rest.Request {
	opts := &corev1.PodLogOptions{
		Container: container,
		Follow:    true,
		Previous:  false,
	}
	return c.Clientset.CoreV1().Pods(namespace).GetLogs(podName, opts)
}

// 辅助函数
func getContainerImage(containers []v1.Container) string {
	if len(containers) > 0 {
		return containers[0].Image
	}
	return ""
}

func formatPorts(ports []v1.ServicePort) string {
	var result string
	for i, p := range ports {
		if i > 0 {
			result += ", "
		}
		result += fmt.Sprintf("%d/%s", p.Port, p.Protocol)
	}
	return result
}

func getNodeStatus(conditions []v1.NodeCondition) string {
	for _, c := range conditions {
		if c.Type == "Ready" {
			if c.Status == "True" {
				return "Ready"
			}
			return "NotReady"
		}
	}
	return "Unknown"
}

func getNodeRoles(labels map[string]string) string {
	roles := ""
	if labels["node-role.kubernetes.io/master"] != "" || labels["node-role.kubernetes.io/control-plane"] != "" {
		roles += "control-plane"
	}
	if labels["node-role.kubernetes.io/worker"] != "" {
		if roles != "" {
			roles += ", "
		}
		roles += "worker"
	}
	if roles == "" {
		return "worker"
	}
	return roles
}

func formatAddresses(addresses []v1.NodeAddress) string {
	for _, addr := range addresses {
		if addr.Type == "InternalIP" {
			return addr.Address
		}
	}
	return ""
}

// 需要导入的包补充
var (
	corev1 "k8s.io/api/core/v1"
	rest  "k8s.io/client-go/rest"
	gin   "github.com/gin-gonic/gin"
)
