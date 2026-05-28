package k8s

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// GetNamespaces 获取Namespace列表
func (c *Client) GetNamespaces() ([]map[string]interface{}, error) {
	namespaces, err := c.Clientset.CoreV1().Namespaces().List(context.Background(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var result []map[string]interface{}
	for _, ns := range namespaces.Items {
		result = append(result, map[string]interface{}{
			"name":       ns.Name,
			"status":     ns.Status.Phase,
			"created_at": ns.CreationTimestamp.Format("2006-01-02 15:04:05"),
		})
	}
	return result, nil
}

// GetDeployments 获取Deployment列表
func (c *Client) GetDeployments(namespace string) ([]map[string]interface{}, error) {
	deployments, err := c.Clientset.AppsV1().Deployments(namespace).List(context.Background(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var result []map[string]interface{}
	for _, d := range deployments.Items {
		image := ""
		if len(d.Spec.Template.Spec.Containers) > 0 {
			image = d.Spec.Template.Spec.Containers[0].Image
		}
		result = append(result, map[string]interface{}{
			"name":             d.Name,
			"namespace":        d.Namespace,
			"replicas":         d.Status.Replicas,
			"ready_replicas":   d.Status.ReadyReplicas,
			"updated_replicas": d.Status.UpdatedReplicas,
			"image":            image,
			"created_at":       d.CreationTimestamp.Format("2006-01-02 15:04:05"),
		})
	}
	return result, nil
}

// GetPods 获取Pod列表
func (c *Client) GetPods(namespace string) ([]map[string]interface{}, error) {
	pods, err := c.Clientset.CoreV1().Pods(namespace).List(context.Background(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var result []map[string]interface{}
	for _, p := range pods.Items {
		result = append(result, map[string]interface{}{
			"name":       p.Name,
			"namespace":  p.Namespace,
			"status":     p.Status.Phase,
			"pod_ip":     p.Status.PodIP,
			"host_ip":    p.Status.HostIP,
			"node_name":  p.Spec.NodeName,
			"created_at": p.CreationTimestamp.Format("2006-01-02 15:04:05"),
		})
	}
	return result, nil
}

// GetServices 获取Service列表
func (c *Client) GetServices(namespace string) ([]map[string]interface{}, error) {
	services, err := c.Clientset.CoreV1().Services(namespace).List(context.Background(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var result []map[string]interface{}
	for _, s := range services.Items {
		ports := ""
		for i, p := range s.Spec.Ports {
			if i > 0 {
				ports += ", "
			}
			ports += fmt.Sprintf("%d/%s", p.Port, p.Protocol)
		}
		result = append(result, map[string]interface{}{
			"name":       s.Name,
			"namespace":  s.Namespace,
			"type":       s.Spec.Type,
			"cluster_ip": s.Spec.ClusterIP,
			"ports":      ports,
		})
	}
	return result, nil
}

// GetNodes 获取Node列表
func (c *Client) GetNodes() ([]map[string]interface{}, error) {
	nodes, err := c.Clientset.CoreV1().Nodes().List(context.Background(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var result []map[string]interface{}
	for _, n := range nodes.Items {
		status := "Unknown"
		for _, c := range n.Status.Conditions {
			if c.Type == "Ready" {
				if c.Status == "True" {
					status = "Ready"
				} else {
					status = "NotReady"
				}
				break
			}
		}
		result = append(result, map[string]interface{}{
			"name":    n.Name,
			"status":  status,
			"kubelet": n.Status.NodeInfo.KubeletVersion,
			"internal_ip": getNodeInternalIP(n.Status.Addresses),
		})
	}
	return result, nil
}

// ScaleDeployment 扩缩容Deployment
func (c *Client) ScaleDeployment(namespace, name string, replicas int32) error {
	deployment, err := c.Clientset.AppsV1().Deployments(namespace).Get(context.Background(), name, metav1.GetOptions{})
	if err != nil {
		return err
	}
	deployment.Spec.Replicas = &replicas
	_, err = c.Clientset.AppsV1().Deployments(namespace).Update(context.Background(), deployment, metav1.UpdateOptions{})
	return err
}

// RestartDeployment 重启Deployment (通过注解触发滚动更新)
func (c *Client) RestartDeployment(namespace, name string) error {
	deployment, err := c.Clientset.AppsV1().Deployments(namespace).Get(context.Background(), name, metav1.GetOptions{})
	if err != nil {
		return err
	}
	if deployment.Spec.Template.Annotations == nil {
		deployment.Spec.Template.Annotations = map[string]string{}
	}
	deployment.Spec.Template.Annotations["kubectl.kubernetes.io/restartedAt"] = metav1.Now().Format("2006-01-02T15:04:05Z07:00")
	_, err = c.Clientset.AppsV1().Deployments(namespace).Update(context.Background(), deployment, metav1.UpdateOptions{})
	return err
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

func getNodeInternalIP(addresses []corev1.NodeAddress) string {
	for _, addr := range addresses {
		if addr.Type == corev1.NodeInternalIP {
			return addr.Address
		}
	}
	return ""
}
