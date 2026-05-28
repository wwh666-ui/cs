package k8s

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"ops-pilot/internal/model"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// Client K8s客户端包装
type Client struct {
	Clientset *kubernetes.Clientset
	Cluster   *model.K8sCluster
}

// GetClient 根据集群配置获取K8s客户端
func GetClient(cluster *model.K8sCluster) (*Client, error) {
	var config *rest.Config
	var err error

	// 优先使用KubeConfig
	if cluster.KubeConfig != "" {
		config, err = clientcmd.RESTConfigFromKubeConfig([]byte(cluster.KubeConfig))
		if err != nil {
			return nil, fmt.Errorf("解析KubeConfig失败: %w", err)
		}
	} else if cluster.APIServer != "" && cluster.Token != "" {
		// 使用API Server + Token方式
		config = &rest.Config{
			Host: cluster.APIServer,
			BearerToken: cluster.Token,
		}

		// 如果有CA证书，添加到配置
		if cluster.CACert != "" {
			certPool := x509.NewCertPool()
			if certPool.AppendCertsFromPEM([]byte(cluster.CACert)) {
				config.TLSClientConfig = rest.TLSClientConfig{
					RootCA: certPool,
				}
			}
		} else {
			config.TLSClientConfig = rest.TLSClientConfig{
				Insecure: true,
			}
		}
	} else {
		return nil, fmt.Errorf("集群配置不完整，需要提供KubeConfig或API Server+Token")
	}

	// 禁用TLS验证（如果未配置证书）
	config.HTTPClient = &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("创建K8s客户端失败: %w", err)
	}

	return &Client{
		Clientset: clientset,
		Cluster:   cluster,
	}, nil
}

// GetServerVersion 获取集群版本
func (c *Client) GetServerVersion() (string, error) {
	info, err := c.Clientset.ServerVersion()
	if err != nil {
		return "", err
	}
	return info.GitVersion, nil
}
