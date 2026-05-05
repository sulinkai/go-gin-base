package common

import "time"

// CommonSystemConfig 系统配置实体
type CommonSystemConfig struct {
	ID             uint      `gorm:"primarykey;comment:'主键'"`
	Code           string    `gorm:"not null;default:'';comment:'编号'"` // 编号
	Type           string    `gorm:"default:'';comment:'类型''"`
	Name           string    `gorm:"not null;default:'';comment:'键'"`
	Value          string    `gorm:"type:text;not null;default:'';comment:'值'"`
	IsDelete       uint8     `gorm:"not null;default:0;comment:'是否删除: 0=否, 1=是'"`
	Status         int       `gorm:"not null;default:1;comment:'状态'"`   // 状态
	Remark         string    `gorm:"not null;default:'';comment:'备注'"`  // 备注
	CreateUserCode string    `gorm:"not null;default:'';comment:'创建人'"` // 创建人
	CreateTime     time.Time `gorm:"autoCreateTime;not null;comment:'创建时间'"`
	UpdateTime     time.Time `gorm:"autoUpdateTime;not null;comment:'更新时间'"`
	UpdateUserCode string    `gorm:"not null;default:'';comment:'更新人'"` // 更新人
	DeleteTime     time.Time `gorm:"default:null;comment:'删除时间'"`       // 删除时间
}
