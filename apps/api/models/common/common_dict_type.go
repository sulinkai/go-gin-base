package common

import "time"

// CommonDictType 字典类型实体
type CommonDictType struct {
	ID             uint      `gorm:"primarykey;comment:'主键'"`
	Code           string    `gorm:"not null;default:'';comment:'编号'"` // 编号
	DictName       string    `gorm:"not null;default:'';comment:'字典名称''"`
	DictType       string    `gorm:"not null;default:'';comment:'字典类型'"`
	DictRemark     string    `gorm:"not null;default:'';comment:'字典备注'"`
	DictStatus     uint8     `gorm:"not null;default:1;comment:'字典状态: 0=停用, 1=正常'"`
	IsDelete       uint8     `gorm:"not null;default:0;comment:'是否删除: 0=否, 1=是'"`
	Status         int       `gorm:"not null;default:1;comment:'状态'"`   // 状态
	Remark         string    `gorm:"not null;default:'';comment:'备注'"`  // 备注
	CreateUserCode string    `gorm:"not null;default:'';comment:'创建人'"` // 创建人
	CreateTime     time.Time `gorm:"autoCreateTime;not null;comment:'创建时间'"`
	UpdateTime     time.Time `gorm:"autoUpdateTime;not null;comment:'更新时间'"`
	UpdateUserCode string    `gorm:"not null;default:'';comment:'更新人'"` // 更新人
	DeleteTime     time.Time `gorm:"default:null;comment:'删除时间'"`       // 删除时间
}
