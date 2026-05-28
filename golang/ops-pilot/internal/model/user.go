package model

import (
	"time"
)

// User 用户表
type User struct {
	BaseModel
	Username     string     `gorm:"size:50;unique;not null;comment:用户名" json:"username"`
	Password     string     `gorm:"size:255;not null;comment:密码" json:"-"`
	Nickname     string     `gorm:"size:50;comment:昵称" json:"nickname"`
	Email        string     `gorm:"size:100;comment:邮箱" json:"email"`
	Phone        string     `gorm:"size:20;comment:手机号" json:"phone"`
	Avatar       string     `gorm:"size:255;comment:头像" json:"avatar"`
	Status       *int8      `gorm:"default:1;comment:状态 1启用 0禁用" json:"status"`
	LastLoginAt  *time.Time `gorm:"comment:最后登录时间" json:"last_login_at"`
	Roles        []Role     `gorm:"many2many:user_roles;" json:"roles,omitempty"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

// Role 角色表
type Role struct {
	BaseModel
	Name        string `gorm:"size:50;unique;not null;comment:角色标识" json:"name"`
	DisplayName string `gorm:"size:100;comment:角色显示名" json:"display_name"`
	Description string `gorm:"size:255;comment:描述" json:"description"`
	Status      *int8  `gorm:"default:1;comment:状态 1启用 0禁用" json:"status"`
	Menus       []Menu `gorm:"many2many:role_menus;" json:"menus,omitempty"`
}

func (Role) TableName() string {
	return "roles"
}

// Menu 菜单表
type Menu struct {
	BaseModel
	ParentID    uint64 `gorm:"default:0;comment:父菜单ID" json:"parent_id"`
	Name        string `gorm:"size:50;not null;comment:菜单名称" json:"name"`
	Path        string `gorm:"size:255;comment:路由路径" json:"path"`
	Component   string `gorm:"size:255;comment:前端组件" json:"component"`
	Icon        string `gorm:"size:50;comment:图标" json:"icon"`
	Type        int8   `gorm:"not null;comment:类型 1目录 2菜单 3按钮" json:"type"`
	Permission  string `gorm:"size:100;comment:权限标识" json:"permission"`
	Sort        int    `gorm:"default:0;comment:排序" json:"sort"`
	Status      *int8  `gorm:"default:1;comment:状态 1启用 0禁用" json:"status"`
	Children    []Menu `gorm:"-" json:"children,omitempty"`
}

func (Menu) TableName() string {
	return "menus"
}

// UserRole 用户角色关联
type UserRole struct {
	UserID uint64 `gorm:"primaryKey" json:"user_id"`
	RoleID uint64 `gorm:"primaryKey" json:"role_id"`
}

func (UserRole) TableName() string {
	return "user_roles"
}

// RoleMenu 角色菜单关联
type RoleMenu struct {
	RoleID uint64 `gorm:"primaryKey" json:"role_id"`
	MenuID uint64 `gorm:"primaryKey" json:"menu_id"`
}

func (RoleMenu) TableName() string {
	return "role_menus"
}
