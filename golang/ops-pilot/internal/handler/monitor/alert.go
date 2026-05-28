package monitor

import (
	"ops-pilot/internal/dao"
	"ops-pilot/internal/model"
	"ops-pilot/pkg/response"

	"github.com/gin-gonic/gin"
)

// GetAlertRules 获取告警规则列表
func GetAlertRules(c *gin.Context) {
	var rules []model.AlertRule
	dao.DB.Find(&rules)

	var result []gin.H
	for _, r := range rules {
		result = append(result, gin.H{
			"id":          r.ID,
			"name":        r.Name,
			"expr":        r.Expr,
			"duration":    r.Duration,
			"severity":    r.Severity,
			"summary":     r.Summary,
			"status":      r.Status,
			"description": r.Description,
		})
	}

	response.Success(c, result)
}

// CreateAlertRule 创建告警规则
func CreateAlertRule(c *gin.Context) {
	var req struct {
		Name           string   `json:"name" binding:"required"`
		Expr           string   `json:"expr" binding:"required"`
		Duration       string   `json:"duration"`
		Severity      string   `json:"severity"`
		Summary        string   `json:"summary"`
		Description    string   `json:"description"`
		NotifyChannels []string `json:"notify_channels"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	rule := model.AlertRule{
		Name:        req.Name,
		Expr:        req.Expr,
		Duration:    req.Duration,
		Severity:    req.Severity,
		Summary:     req.Summary,
		Description: req.Description,
	}

	if err := dao.DB.Create(&rule).Error; err != nil {
		response.ServerError(c, "创建规则失败")
		return
	}

	response.Success(c, gin.H{"id": rule.ID})
}

// UpdateAlertRule 更新告警规则
func UpdateAlertRule(c *gin.Context) {
	response.Success(c, nil)
}

// DeleteAlertRule 删除告警规则
func DeleteAlertRule(c *gin.Context) {
	ruleID := c.Param("id")
	dao.DB.Delete(&model.AlertRule{}, ruleID)
	response.Success(c, nil)
}

// GetAlertHistories 获取告警历史
func GetAlertHistories(c *gin.Context) {
	var histories []model.AlertHistory
	dao.DB.Order("created_at desc").Find(&histories)

	var result []gin.H
	for _, h := range histories {
		result = append(result, gin.H{
			"id":          h.ID,
			"rule_name":   h.RuleName,
			"severity":    h.Severity,
			"metric":      h.Metric,
			"value":       h.Value,
			"status":      h.Status,
			"notified_at": h.NotifiedAt,
			"resolved_at": h.ResolvedAt,
		})
	}

	response.Success(c, result)
}

// QueryPrometheus 查询Prometheus指标
func QueryPrometheus(c *gin.Context) {
	response.Success(c, gin.H{"message": "Prometheus查询暂未实现"})
}
