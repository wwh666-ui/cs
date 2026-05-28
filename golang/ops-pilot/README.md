# OpsPilot - 运维平台

基于 Go + Vue 3 的运维管理平台，支持 K8s、Jenkins、服务器资产等统一管理。

## 技术栈

### 后端
- Go 1.22 + Gin
- GORM (MySQL)
- Redis
- JWT 认证
- client-go (K8s)
- gojenkins

### 前端
- Vue 3 + Vite
- Element Plus
- Pinia + Vue Router
- Axios
- xterm.js

## 快速开始

### 1. 初始化数据库
```bash
mysql -u root -p < scripts/init.sql
```

### 2. 配置修改
编辑 `configs/config.yaml`，修改数据库连接信息。

### 3. 启动后端
```bash
cd D:\golang\ops-pilot
go mod tidy
go run cmd/server/main.go
```
后端运行在 `http://localhost:8080`

### 4. 启动前端
```bash
cd web
npm install
npm run dev
```
前端运行在 `http://localhost:5173`

### 5. 登录
- 用户名: `admin`
- 密码: `admin123`

## Docker 部署
```bash
docker-compose -f docker/docker-compose.yml up -d
```

## 项目结构
```
ops-pilot/
├── cmd/server/          # 后端入口
├── internal/            # 内部代码 (handler, service, model, dao, middleware, router)
├── pkg/                # 公共包 (k8s, jenkins, auth, response)
├── web/                # 前端 Vue 3 项目
├── configs/            # 配置文件
├── docker/             # Docker 配置
└── scripts/            # 初始化脚本
```

## API 接口概览

### 认证
- POST `/api/v1/auth/login` - 登录

### 用户管理
- GET `/api/v1/users` - 用户列表
- POST `/api/v1/users` - 创建用户
- PUT `/api/v1/users/:id` - 更新用户
- DELETE `/api/v1/users/:id` - 删除用户

### K8s管理
- GET `/api/v1/k8s/clusters` - 集群列表
- POST `/api/v1/k8s/clusters` - 添加集群
- GET `/api/v1/k8s/clusters/:id/namespaces` - Namespace列表
- GET `/api/v1/k8s/clusters/:id/deployments` - Deployment列表
- PUT `/api/v1/k8s/clusters/:id/deployments/:ns/:name/scale` - 扩缩容
- GET `/api/v1/k8s/clusters/:id/pods` - Pod列表
- GET `/api/v1/k8s/clusters/:id/services` - Service列表
- GET `/api/v1/k8s/clusters/:id/nodes` - Node列表

### Jenkins
- GET `/api/v1/jenkins/configs` - 配置列表
- POST `/api/v1/jenkins/configs` - 添加配置
- GET `/api/v1/jenkins/:id/jobs` - Job列表
- POST `/api/v1/jenkins/:id/jobs/:jobName/build` - 触发构建

### 监控告警
- GET `/api/v1/monitor/alert-rules` - 告警规则列表
- POST `/api/v1/monitor/alert-rules` - 创建规则
- GET `/api/v1/monitor/alerts` - 告警历史

## 下一步开发建议

1. **依赖安装**: 在项目目录下运行 `go mod tidy` 安装 Go 依赖
2. **前端依赖**: 在 `web/` 目录运行 `npm install` 安装前端依赖
3. **数据库**: 创建 MySQL 数据库 `opspilot` 并执行 `scripts/init.sql`
4. **功能完善**: 各模块的基础框架已搭建，可根据实际需求完善具体业务逻辑
5. **WebSocket**: K8s Pod 终端和日志流需要完善 WebSocket 实现
