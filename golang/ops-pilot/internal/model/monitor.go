package model

// AlertRule 告警规则
type AlertRule struct {
	BaseModel
	Name         string `gorm:"size:100;not null;comment:规则名称" json:"name"`
	Expr          string `gorm:"size:500;not null;comment:PromQL表达式" json:"expr"`
	Duration      string `gorm:"size:20;comment:持续时间" json:"duration"`
	Severity      string `gorm:"size:20;comment:严重级别" json:"severity"`
	Summary       string `gorm:"size:255;comment:概要" json:"summary"`
	Description   string `gorm:"size:500;comment:描述" json:"description"`
	NotifyChannels string `gorm:"type:text;comment:通知渠道JSON" json:"notify_channels"`
	Status        *int8  `gorm:"default:1;comment:状态 1启用 0禁用" json:"status"`
}

func (AlertRule) TableName() string {
	return "alert_rules"
}

// AlertHistory 告警历史
type AlertHistory struct {
	BaseModel
	RuleID    uint64 `gorm:"comment:规则ID" json:"rule_id"`
	RuleName  string `gorm:"size:100;comment:规则名称" json:"rule_name"`
	Severity  string `gorm:"size:20;comment:严重级别" json:"severity"`
	Metric    string `gorm:"type:text;comment:触发指标" json:"metric"`
	Value     string `gorm:"size:100;comment:触发值" json:"value"`
	Status    *int8  `gorm:"default:0;comment:0触发 1恢复 2已处理" json:"status"`
	NotifiedAt *Time  `gorm:"comment:通知时间" json:"notified_at"`
	ResolvedAt *Time  `gorm:"comment:恢复时间" json:"resolved_at"`
}

func (AlertHistory) TableName() string {
	return "alert_histories"
}
