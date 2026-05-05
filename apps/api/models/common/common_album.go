package common

import "time"

// Album 相册实体
type CommonAlbum struct {
	ID             uint      `gorm:"primarykey;comment:'主键ID'"`
	Code           string    `gorm:"not null;default:'';comment:'编号'"` // 编号
	Cid            uint      `gorm:"not null;default:0;comment:'类目ID'"`
	Aid            uint      `gorm:"not null;default:0;comment:'管理ID'"`
	Uid            uint      `gorm:"not null;default:0;comment:'用户ID'"`
	Type           int       `gorm:"not null;default:10;comment:'文件类型: [10=图片, 20=视频]''"`
	Name           string    `gorm:"not null;default:'';comment:'文件名称''"`
	Uri            string    `gorm:"not null;comment:'文件路径'"`
	Ext            string    `gorm:"not null;default:'';comment:'文件扩展'"`
	Size           int64     `gorm:"not null;default:0;comment:文件大小"`
	IsDelete       uint8     `gorm:"not null;default:0;comment:'是否删除: 0=否, 1=是'"`
	Status         int       `gorm:"not null;default:1;comment:'状态'"`   // 状态
	Remark         string    `gorm:"not null;default:'';comment:'备注'"`  // 备注
	CreateUserCode string    `gorm:"not null;default:'';comment:'创建人'"` // 创建人
	CreateTime     time.Time `gorm:"autoCreateTime;not null;comment:'创建时间'"`
	UpdateTime     time.Time `gorm:"autoUpdateTime;not null;comment:'更新时间'"`
	UpdateUserCode string    `gorm:"not null;default:'';comment:'更新人'"` // 更新人
	DeleteTime     time.Time `gorm:"default:null;comment:'删除时间'"`       // 删除时间
}

// CommonAlbumCate 相册分类实体
type CommonAlbumCate struct {
	ID             uint      `gorm:"primarykey;comment:'主键ID'"`
	Code           string    `gorm:"not null;default:'';comment:'编号'"` // 编号
	Pid            uint      `gorm:"not null;default:0;comment:'父级ID'"`
	Type           int       `gorm:"not null;default:10;comment:'文件类型: [10=图片, 20=视频]''"`
	Name           string    `gorm:"not null;default:'';comment:'分类名称''"`
	IsDelete       uint8     `gorm:"not null;default:0;comment:'是否删除: 0=否, 1=是'"`
	Status         int       `gorm:"not null;default:1;comment:'状态'"`   // 状态
	Remark         string    `gorm:"not null;default:'';comment:'备注'"`  // 备注
	CreateUserCode string    `gorm:"not null;default:'';comment:'创建人'"` // 创建人
	CreateTime     time.Time `gorm:"autoCreateTime;not null;comment:'创建时间'"`
	UpdateTime     time.Time `gorm:"autoUpdateTime;not null;comment:'更新时间'"`
	UpdateUserCode string    `gorm:"not null;default:'';comment:'更新人'"` // 更新人
	DeleteTime     time.Time `gorm:"default:null;comment:'删除时间'"`       // 删除时间
}
