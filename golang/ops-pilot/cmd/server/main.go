package main

import (
	"fmt"
	"log"
	"net/http"
	"ops-pilot/internal/config"
	"ops-pilot/internal/dao"
	"ops-pilot/internal/model"
	"ops-pilot/internal/router"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	// 初始化配置
	if err := config.Init("configs/config.yaml"); err != nil {
		log.Fatalf("初始化配置失败: %v", err)
	}

	cfg := config.Get()

	// 初始化数据库
	if err := dao.InitMySQL(); err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}

	// 初始化Redis
	if err := dao.InitRedis(); err != nil {
		log.Fatalf("初始化Redis失败: %v", err)
	}

	// 自动迁移数据库表
	if err := dao.AutoMigrate(); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	// 初始化默认数据
	initDefaultData()

	// 设置Gin模式
	gin.SetMode(cfg.Server.Mode)

	// 设置路由
	r := router.SetupRouter()

	// 启动服务
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("服务启动在 http://localhost%s", addr)
	log.Printf("健康检查: http://localhost%s/health", addr)

	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}

// initDefaultData 初始化默认数据（管理员账号和菜单）
func initDefaultData() {
	// 检查是否有管理员账号
	var count int64
	dao.DB.Model(&dao.DB).Raw("SELECT COUNT(*) FROM users WHERE username = 'admin'").Scan(&count)
	if count == 0 {
		// 创建管理员密码
		hashedPassword, _ := hashPassword("admin123")

		admin := map[string]interface{}{
			"username": "admin",
			"password": hashedPassword,
			"nickname": "管理员",
			"status":   1,
		}
		dao.DB.Exec("INSERT INTO users (username, password, nickname, status, created_at, updated_at) VALUES (?, ?, ?, ?, NOW(), NOW())",
			admin["username"], admin["password"], admin["nickname"], admin["status"])

		log.Println("已创建默认管理员账号: admin / admin123")
	}

	// 初始化默认菜单
	initDefaultMenus()
}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// initDefaultMenus 初始化默认菜单
func initDefaultMenus() {
	defaultMenus := []map[string]interface{}{
		{"parent_id": 0, "name": "系统管理", "path": "/system", "component": "", "icon": "Setting", "type": 1, "permission": "", "sort": 1},
		{"parent_id": 1, "name": "用户管理", "path": "/system/users", "component": "user/users", "icon": "User", "type": 2, "permission": "user:list", "sort": 1},
		{"parent_id": 1, "name": "角色管理", "path": "/system/roles", "component": "user/roles", "icon": "Key", "type": 2, "permission": "role:list", "sort": 2},
		{"parent_id": 1, "name": "菜单管理", "path": "/system/menus", "component": "user/menus", "icon": "Menu", "type": 2, "permission": "menu:list", "sort": 3},
		{"parent_id": 0, "name": "资产管理", "path": "/server", "component": "", "icon": "Monitor", "type": 1, "permission": "", "sort": 2},
		{"parent_id": 5, "name": "服务器列表", "path": "/server/list", "component": "server/list", "icon": "Server", "type": 2, "permission": "server:list", "sort": 1},
		{"parent_id": 0, "name": "容器管理", "path": "/k8s", "component": "", "icon": "Box", "type": 1, "permission": "", "sort": 3},
		{"parent_id": 7, "name": "集群管理", "path": "/k8s/clusters", "component": "k8s/clusters", "icon": "Cluster", "type": 2, "permission": "k8s:cluster:list", "sort": 1},
		{"parent_id": 7, "name": "工作负载", "path": "/k8s/workloads", "component": "k8s/workloads", "icon": "Workload", "type": 2, "permission": "k8s:workload:list", "sort": 2},
		{"parent_id": 0, "name": "CI/CD", "path": "/jenkins", "component": "", "icon": "Cpu", "type": 1, "permission": "", "sort": 4},
		{"parent_id": 10, "name": "Jenkins管理", "path": "/jenkins/configs", "component": "jenkins/configs", "icon": "Jenkins", "type": 2, "permission": "jenkins:config:list", "sort": 1},
		{"parent_id": 0, "name": "监控告警", "path": "/monitor", "component": "", "icon": "DataLine", "type": 1, "permission": "", "sort": 5},
		{"parent_id": 12, "name": "告警规则", "path": "/monitor/rules", "component": "monitor/rules", "icon": "Warning", "type": 2, "permission": "monitor:rule:list", "sort": 1},
		{"parent_id": 12, "name": "告警历史", "path": "/monitor/alerts", "component": "monitor/alerts", "icon": "Bell", "type": 2, "permission": "monitor:alert:list", "sort": 2},
		{"parent_id": 0, "name": "日志管理", "path": "/log", "component": "", "icon": "Document", "type": 1, "permission": "", "sort": 6},
		{"parent_id": 15, "name": "日志查询", "path": "/log/query", "component": "log/query", "icon": "Search", "type": 2, "permission": "log:query", "sort": 1},
	}

	for _, menu := range defaultMenus {
		var count int64
		dao.DB.Model(&model.Menu{}).Where("name = ? AND parent_id = ?", menu["name"], menu["parent_id"]).Count(&count)
		if count == 0 {
			dao.DB.Exec("INSERT INTO menus (parent_id, name, path, component, icon, type, permission, sort, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 1, NOW(), NOW())",
				menu["parent_id"], menu["name"], menu["path"], menu["component"], menu["icon"], menu["type"], menu["permission"], menu["sort"])
		}
	}
}
