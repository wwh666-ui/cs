package model

// JenkinsConfig Jenkins配置
type JenkinsConfig struct {
	BaseModel
	Name        string `gorm:"size:100;not null;comment:配置名称" json:"name"`
	URL         string `gorm:"size:255;not null;comment:Jenkins地址" json:"url"`
	Username    string `gorm:"size:100;comment:用户名" json:"username"`
	APIToken    string `gorm:"size:255;comment:API Token" json:"-"`
	Description string `gorm:"size:500;comment:描述" json:"description"`
	Status      *int8  `gorm:"default:1;comment:状态 1启用 0禁用" json:"status"`
}

func (JenkinsConfig) TableName() string {
	return "jenkins_configs"
}
