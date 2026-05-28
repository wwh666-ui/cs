-- OpsPilot 运维平台数据库初始化脚本
-- 创建数据库（如果不存在）
CREATE DATABASE IF NOT EXISTS opspilot CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci;

USE opspilot;

-- 用户表
CREATE TABLE IF NOT EXISTS users (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    username VARCHAR(50) UNIQUE NOT NULL COMMENT '用户名',
    password VARCHAR(255) NOT NULL COMMENT '密码(BCrypt)',
    nickname VARCHAR(50) COMMENT '昵称',
    email VARCHAR(100) COMMENT '邮箱',
    phone VARCHAR(20) COMMENT '手机号',
    avatar VARCHAR(255) COMMENT '头像',
    status TINYINT DEFAULT 1 COMMENT '状态 1启用 0禁用',
    last_login_at DATETIME COMMENT '最后登录时间',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户表';

-- 角色表
CREATE TABLE IF NOT EXISTS roles (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(50) UNIQUE NOT NULL COMMENT '角色标识',
    display_name VARCHAR(100) COMMENT '角色显示名',
    description VARCHAR(255) COMMENT '描述',
    status TINYINT DEFAULT 1,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='角色表';

-- 用户角色关联
CREATE TABLE IF NOT EXISTS user_roles (
    user_id BIGINT NOT NULL,
    role_id BIGINT NOT NULL,
    PRIMARY KEY (user_id, role_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户角色关联';

-- 菜单/权限表
CREATE TABLE IF NOT EXISTS menus (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    parent_id BIGINT DEFAULT 0 COMMENT '父菜单ID',
    name VARCHAR(50) NOT NULL COMMENT '菜单名称',
    path VARCHAR(255) COMMENT '路由路径',
    component VARCHAR(255) COMMENT '前端组件',
    icon VARCHAR(50) COMMENT '图标',
    type TINYINT NOT NULL COMMENT '类型 1目录 2菜单 3按钮',
    permission VARCHAR(100) COMMENT '权限标识',
    sort INT DEFAULT 0 COMMENT '排序',
    status TINYINT DEFAULT 1,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='菜单表';

-- 角色菜单关联
CREATE TABLE IF NOT EXISTS role_menus (
    role_id BIGINT NOT NULL,
    menu_id BIGINT NOT NULL,
    PRIMARY KEY (role_id, menu_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='角色菜单关联';

-- 服务器资产表
CREATE TABLE IF NOT EXISTS servers (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(100) NOT NULL COMMENT '服务器名称',
    ip VARCHAR(50) NOT NULL COMMENT 'IP地址',
    port INT DEFAULT 22 COMMENT 'SSH端口',
    username VARCHAR(50) NOT NULL COMMENT 'SSH用户名',
    auth_type TINYINT DEFAULT 1 COMMENT '认证方式 1密码 2密钥',
    password VARCHAR(255) COMMENT 'SSH密码(加密)',
    private_key TEXT COMMENT 'SSH私钥',
    os VARCHAR(50) COMMENT '操作系统',
    arch VARCHAR(20) COMMENT '架构',
    cpu INT COMMENT 'CPU核数',
    memory INT COMMENT '内存GB',
    disk VARCHAR(100) COMMENT '磁盘信息',
    status TINYINT DEFAULT 1 COMMENT '状态 1在线 0离线',
    tags JSON COMMENT '标签',
    description VARCHAR(500),
    group_id BIGINT COMMENT '分组ID',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='服务器资产表';

-- 服务器分组
CREATE TABLE IF NOT EXISTS server_groups (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(50) NOT NULL,
    parent_id BIGINT DEFAULT 0,
    sort INT DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='服务器分组';

-- K8s集群配置
CREATE TABLE IF NOT EXISTS k8s_clusters (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(100) NOT NULL COMMENT '集群名称',
    alias VARCHAR(50) COMMENT '别名',
    kubeconfig TEXT COMMENT 'KubeConfig内容',
    api_server VARCHAR(255) COMMENT 'API Server地址',
    token VARCHAR(500) COMMENT 'ServiceAccount Token',
    ca_cert TEXT COMMENT 'CA证书',
    version VARCHAR(50) COMMENT 'K8s版本',
    status TINYINT DEFAULT 1,
    description VARCHAR(500),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='K8s集群配置';

-- Jenkins配置
CREATE TABLE IF NOT EXISTS jenkins_configs (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(100) NOT NULL COMMENT '配置名称',
    url VARCHAR(255) NOT NULL COMMENT 'Jenkins地址',
    username VARCHAR(100) COMMENT '用户名',
    api_token VARCHAR(255) COMMENT 'API Token',
    description VARCHAR(500),
    status TINYINT DEFAULT 1,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='Jenkins配置';

-- 告警规则
CREATE TABLE IF NOT EXISTS alert_rules (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(100) NOT NULL COMMENT '规则名称',
    expr VARCHAR(500) NOT NULL COMMENT 'PromQL表达式',
    duration VARCHAR(20) COMMENT '持续时间',
    severity VARCHAR(20) COMMENT '严重级别 info/warn/critical',
    summary VARCHAR(255) COMMENT '概要',
    description VARCHAR(500) COMMENT '描述',
    notify_channels JSON COMMENT '通知渠道',
    status TINYINT DEFAULT 1,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='告警规则';

-- 告警历史
CREATE TABLE IF NOT EXISTS alert_histories (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    rule_id BIGINT NOT NULL,
    rule_name VARCHAR(100),
    severity VARCHAR(20),
    metric VARCHAR(500) COMMENT '触发指标',
    value VARCHAR(100) COMMENT '触发值',
    status TINYINT DEFAULT 0 COMMENT '0触发 1恢复 2已处理',
    notified_at DATETIME COMMENT '通知时间',
    resolved_at DATETIME COMMENT '恢复时间',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='告警历史';

-- 操作日志
CREATE TABLE IF NOT EXISTS operation_logs (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    user_id BIGINT,
    username VARCHAR(50),
    method VARCHAR(10) COMMENT 'HTTP方法',
    path VARCHAR(255) COMMENT '请求路径',
    ip VARCHAR(50) COMMENT 'IP地址',
    user_agent VARCHAR(500),
    request_body TEXT,
    response_code INT,
    latency_ms INT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='操作日志';

-- 插入默认角色
INSERT IGNORE INTO roles (name, display_name, description) VALUES
('admin', '管理员', '系统管理员，拥有所有权限'),
('user', '普通用户', '普通用户角色');

-- 插入默认菜单
INSERT IGNORE INTO menus (parent_id, name, path, component, icon, type, permission, sort) VALUES
(0, '系统管理', '/system', '', 'Setting', 1, '', 1),
(1, '用户管理', '/system/users', 'user/users', 'User', 2, 'user:list', 1),
(1, '角色管理', '/system/roles', 'user/roles', 'Key', 2, 'role:list', 2),
(1, '菜单管理', '/system/menus', 'user/menus', 'Menu', 2, 'menu:list', 3),
(0, '资产管理', '/server', '', 'Monitor', 1, '', 2),
(4, '服务器列表', '/server/list', 'server/list', 'Server', 2, 'server:list', 1),
(0, '容器管理', '/k8s', '', 'Box', 1, '', 3),
(6, '集群管理', '/k8s/clusters', 'k8s/clusters', 'Cluster', 2, 'k8s:cluster:list', 1),
(6, '工作负载', '/k8s/workloads', 'k8s/workloads', 'Workload', 2, 'k8s:workload:list', 2),
(0, 'CI/CD', '/jenkins', '', 'Cpu', 1, '', 4),
(9, 'Jenkins管理', '/jenkins/configs', 'jenkins/configs', 'Jenkins', 2, 'jenkins:config:list', 1),
(0, '监控告警', '/monitor', '', 'DataLine', 1, '', 5),
(11, '告警规则', '/monitor/rules', 'monitor/rules', 'Warning', 2, 'monitor:rule:list', 1),
(11, '告警历史', '/monitor/alerts', 'monitor/alerts', 'Bell', 2, 'monitor:alert:list', 2),
(0, '日志管理', '/log', '', 'Document', 1, '', 6),
(14, '日志查询', '/log/query', 'log/query', 'Search', 2, 'log:query', 1);
