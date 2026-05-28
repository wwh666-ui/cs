package model

// K8sCluster K8s集群配置
type K8sCluster struct {
	BaseModel
	Name        string `gorm:"size:100;not null;comment:集群名称" json:"name"`
	Alias        string `gorm:"size:50;comment:别名" json:"alias"`
	KubeConfig   string `gorm:"type:text;comment:KubeConfig内容" json:"-"`
	APIServer    string `gorm:"size:255;comment:API Server地址" json:"api_server"`
	Token        string `gorm:"size:500;comment:ServiceAccount Token" json:"-"`
	CACert       string `gorm:"type:text;comment:CA证书" json:"-"`
	Version      string `gorm:"size:50;comment:K8s版本" json:"version"`
	Status       *int8  `gorm:"default:1;comment:状态 1启用 0禁用" json:"status"`
	Description  string `gorm:"size:500;comment:描述" json:"description"`
}

func (K8sCluster) TableName() string {
	return "k8s_clusters"
}
