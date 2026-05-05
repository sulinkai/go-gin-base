package task

import "time"

// TaskTimer 定时任务模型
type TaskTimer struct {
	ID             uint      `gorm:"primarykey;comment:'主键'"`
	Code           string    `gorm:"not null;default:'';comment:'编号'"` // 编号
	Key            string    `gorm:"uniqueIndex;not null;comment:'任务标识(映射代码函数)'"`
	Name           string    `gorm:"not null;default:'';comment:'任务名称'"`
	IntervalSec    int       `gorm:"not null;default:60;comment:'执行间隔(秒)'"`
	IsDelete       uint8     `gorm:"not null;default:0;comment:'是否删除: 0=否, 1=是'"`
	Status         int       `gorm:"not null;default:1;comment:'状态: 1=启动, 0=暂停'"`
	Remark         string    `gorm:"not null;default:'';comment:'备注'"`  // 备注
	CreateUserCode string    `gorm:"not null;default:'';comment:'创建人'"` // 创建人
	CreateTime     time.Time `gorm:"autoCreateTime;not null;comment:'创建时间'"`
	UpdateTime     time.Time `gorm:"autoUpdateTime;not null;comment:'更新时间'"`
	UpdateUserCode string    `gorm:"not null;default:'';comment:'更新人'"` // 更新人
	DeleteTime     time.Time `gorm:"default:null;comment:'删除时间'"`       // 删除时间
}
