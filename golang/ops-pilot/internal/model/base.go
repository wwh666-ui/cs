package model

import (
	"time"
)

// BaseModel 基础模型，包含公共字段
type BaseModel struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// BaseModelWithStatus 带状态的基类
type BaseModelWithStatus struct {
	BaseModel
	Status *int8 `gorm:"default:1;comment:状态 1启用 0禁用" json:"status"`
}
