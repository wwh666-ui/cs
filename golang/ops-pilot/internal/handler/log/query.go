package log

import (
	"ops-pilot/pkg/response"

	"github.com/gin-gonic/gin"
)

// QueryLogs 日志查询
func QueryLogs(c *gin.Context) {
	response.Success(c, gin.H{"message": "日志查询功能开发中"})
}

// StreamLogs 实时日志流
func StreamLogs(c *gin.Context) {
	response.Success(c, gin.H{"message": "实时日志流功能开发中"})
}
