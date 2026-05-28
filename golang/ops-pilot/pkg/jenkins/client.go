package jenkins

import (
	"fmt"

	gojenkins "github.com/bndr/gojenkins"
)

// Client Jenkins客户端包装
type Client struct {
	J *gojenkins.Jenkins
}

// NewClient 创建Jenkins客户端
func NewClient(url, username, apiToken string) (*Client, error) {
	j, err := gojenkins.CreateJenkins(nil, url, username, apiToken).Init()
	if err != nil {
		return nil, fmt.Errorf("连接Jenkins失败: %w", err)
	}
	return &Client{J: j}, nil
}

// GetJobs 获取Job列表
func (c *Client) GetJobs() ([]map[string]interface{}, error) {
	jobs := c.J.GetAllJobs()
	var result []map[string]interface{}
	for _, j := range jobs {
		result = append(result, map[string]interface{}{
			"name":     j.GetName(),
			"url":      j.GetDetails().URL,
			"status":   j.GetDetails().Color,
			"buildable": j.GetDetails().Buildable,
		})
	}
	return result, nil
}

// GetJob 获取Job详情
func (c *Client) GetJob(name string) (map[string]interface{}, error) {
	job, err := c.J.GetJob(name)
	if err != nil {
		return nil, err
	}
	d := job.GetDetails()
	return map[string]interface{}{
		"name":        d.Name,
		"url":         d.URL,
		"description": d.Description,
		"buildable":   d.Buildable,
		"color":       d.Color,
	}, nil
}

// BuildJob 触发构建
func (c *Client) BuildJob(name string) error {
	_, err := c.J.BuildJob(name, nil)
	return err
}

// GetBuildHistory 获取构建历史
func (c *Client) GetBuildHistory(jobName string) ([]map[string]interface{}, error) {
	job, err := c.J.GetJob(jobName)
	if err != nil {
		return nil, err
	}
	builds := job.GetBuilds()
	var result []map[string]interface{}
	for _, b := range builds {
		result = append(result, map[string]interface{}{
			"number":   b.GetBuildNumber(),
			"status":   b.GetResult(),
			"url":      b.GetUrl(),
			"duration": b.GetDuration(),
		})
	}
	return result, nil
}

// GetBuildLog 获取构建日志
func (c *Client) GetBuildLog(jobName string, buildNumber int64) (string, error) {
	job, err := c.J.GetJob(jobName)
	if err != nil {
		return "", err
	}
	build, err := job.GetBuild(buildNumber)
	if err != nil {
		return "", err
	}
	return build.GetConsoleOutput()
}
