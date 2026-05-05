package resp

import "inuang/core"

// CommonUploadFileResp 上传图片返回信息
type CommonUploadFileResp struct {
	ID   uint   `json:"id" structs:"id"`     // 主键
	Cid  uint   `json:"cid" structs:"cid"`   // 类目ID
	Aid  uint   `json:"aid" structs:"aid"`   // 管理ID
	Uid  uint   `json:"uid" structs:"uid"`   // 用户ID
	Type int    `json:"type" structs:"type"` // 文件类型: [10=图片, 20=视频]
	Name string `json:"name" structs:"name"` // 文件名称
	Uri  string `json:"url" structs:"url"`   // 文件路径
	Path string `json:"path" structs:"path"` // 访问地址
	Ext  string `json:"ext" structs:"ext"`   // 文件扩展
	Size int64  `json:"size" structs:"size"` // 文件大小
}

// CommonAlbumListResp 相册文件列表返回信息
type CommonAlbumListResp struct {
	ID         uint                `json:"id" structs:"id"`                 // 主键
	Cid        uint                `json:"cid" structs:"cid"`               // 所属类目
	Name       string              `json:"name" structs:"name"`             // 文件名称
	Path       string              `json:"path" structs:"path"`             // 相对路径
	Uri        string              `json:"uri" structs:"uri"`               // 文件路径
	Ext        string              `json:"ext" structs:"ext"`               // 文件扩展
	Size       string              `json:"size" structs:"size"`             // 文件大小
	CreateTime core.OnlyRespTsTime `json:"createTime" structs:"createTime"` // 创建时间
	UpdateTime core.OnlyRespTsTime `json:"updateTime" structs:"updateTime"` // 更新时间
}

// CommonCateListResp 相册分类列表返回信息
type CommonCateListResp struct {
	ID         uint                `json:"id" structs:"id"`                 // 主键
	Pid        uint                `json:"pid" structs:"pid"`               // 父级ID
	Name       string              `json:"name" structs:"name"`             // 分类名称
	CreateTime core.OnlyRespTsTime `json:"createTime" structs:"createTime"` // 创建时间
	UpdateTime core.OnlyRespTsTime `json:"updateTime" structs:"updateTime"` // 更新时间
}

// CommonSettingDictTypeResp 字典类型返回信息
type CommonSettingDictTypeResp struct {
	ID         uint                `json:"id" structs:"id"`                 // 主键
	DictName   string              `json:"dictName" structs:"dictName"`     // 字典名称
	DictType   string              `json:"dictType" structs:"dictType"`     // 字典类型
	DictRemark string              `json:"dictRemark" structs:"dictRemark"` // 字典备注
	DictStatus uint8               `json:"dictStatus" structs:"dictStatus"` // 字典状态
	CreateTime core.OnlyRespTsTime `json:"createTime" structs:"createTime"` // 创建时间
	UpdateTime core.OnlyRespTsTime `json:"updateTime" structs:"updateTime"` // 更新时间
}

// CommonSettingDictDataResp 字典数据返回信息
type CommonSettingDictDataResp struct {
	ID         uint                `json:"id" structs:"id"`                 // 主键
	TypeId     uint                `json:"typeId" structs:"typeId"`         // 类型
	Name       string              `json:"name" structs:"name"`             // 键
	Value      string              `json:"value" structs:"value"`           // 值
	Remark     string              `json:"remark" structs:"remark"`         // 备注
	Sort       uint16              `json:"sort" structs:"sort"`             // 排序
	Status     uint8               `json:"status" structs:"status"`         // 状态: [0=停用, 1=禁用]
	CreateTime core.OnlyRespTsTime `json:"createTime" structs:"createTime"` // 创建时间
	UpdateTime core.OnlyRespTsTime `json:"updateTime" structs:"updateTime"` // 更新时间
}

// CommonSystemConfigResp 系统配置返回信息
type CommonSystemConfigResp struct {
	Name  string `json:"name" structs:"name"`   // 键
	Value string `json:"value" structs:"value"` // 值
}
