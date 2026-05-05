package common

import (
	"inuang/apps/api/models/common"
	"inuang/apps/api/schemas/req"
	"inuang/apps/api/schemas/resp"
	"inuang/config"
	"inuang/core/request"
	"inuang/core/response"
	"inuang/util"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ISettingDictTypeService interface {
	All(c *gin.Context) (res []resp.CommonSettingDictTypeResp, e error)
	List(c *gin.Context, page request.PageReq, listReq req.CommonSettingDictTypeListReq) (res response.PageResp, e error)
	Detail(c *gin.Context, id uint) (res resp.CommonSettingDictTypeResp, e error)
	Add(c *gin.Context, addReq req.CommonSettingDictTypeAddReq) (e error)
	Edit(c *gin.Context, editReq req.CommonSettingDictTypeEditReq) (e error)
	Del(c *gin.Context, delReq req.CommonSettingDictTypeDelReq) (e error)
}

// NewSettingDictTypeService 初始化
func NewSettingDictTypeService(db *gorm.DB) ISettingDictTypeService {
	return &settingDictTypeService{db: db}
}

// settingDictTypeService 字典类型服务实现类
type settingDictTypeService struct {
	db *gorm.DB
}

// All 字典类型所有
func (dtSrv settingDictTypeService) All(c *gin.Context) (res []resp.CommonSettingDictTypeResp, e error) {
	var dictTypes []common.CommonDictType
	err := dtSrv.db.Where("is_delete = ?", 0).Order("id desc").Find(&dictTypes).Error
	if e = response.CheckErr(err, "All Find err"); e != nil {
		return
	}
	res = []resp.CommonSettingDictTypeResp{}
	response.Copy(&res, dictTypes)
	return
}

// List 字典类型列表
func (dtSrv settingDictTypeService) List(c *gin.Context, page request.PageReq, listReq req.CommonSettingDictTypeListReq) (res response.PageResp, e error) {
	limit := page.PageSize
	offset := page.PageSize * (page.PageNo - 1)
	dtModel := dtSrv.db.Model(&common.CommonDictType{}).Where("is_delete = ?", 0)
	if listReq.DictName != "" {
		dtModel = dtModel.Where("dict_name like ?", "%"+listReq.DictName+"%")
	}
	if listReq.DictType != "" {
		dtModel = dtModel.Where("dict_type like ?", "%"+listReq.DictType+"%")
	}
	if listReq.DictStatus >= 0 {
		dtModel = dtModel.Where("dict_status = ?", listReq.DictStatus)
	}
	var count int64
	err := dtModel.Count(&count).Error
	if e = response.CheckErr(err, "List Count err"); e != nil {
		return
	}
	var dts []common.CommonDictType
	err = dtModel.Limit(limit).Offset(offset).Order("id desc").Find(&dts).Error
	if e = response.CheckErr(err, "List Find err"); e != nil {
		return
	}
	dtResp := []resp.CommonSettingDictTypeResp{}
	response.Copy(&dtResp, dts)
	return response.PageResp{
		PageNo:   page.PageNo,
		PageSize: page.PageSize,
		Count:    count,
		Lists:    dtResp,
	}, nil
}

// Detail 字典类型详情
func (dtSrv settingDictTypeService) Detail(c *gin.Context, id uint) (res resp.CommonSettingDictTypeResp, e error) {
	var dt common.CommonDictType
	err := dtSrv.db.Where("id = ? AND is_delete = ?", id, 0).Limit(1).First(&dt).Error
	if e = response.CheckErrDBNotRecord(err, "字典类型不存在！"); e != nil {
		return
	}
	if e = response.CheckErr(err, "Detail First err"); e != nil {
		return
	}
	response.Copy(&res, dt)
	return
}

// Add 字典类型新增
func (dtSrv settingDictTypeService) Add(c *gin.Context, addReq req.CommonSettingDictTypeAddReq) (e error) {
	if r := dtSrv.db.Where("dict_name = ? AND is_delete = ?", addReq.DictName, 0).Limit(1).First(&common.CommonDictType{}); r.RowsAffected > 0 {
		return response.AssertArgumentError.Make("字典名称已存在！")
	}
	if r := dtSrv.db.Where("dict_type = ? AND is_delete = ?", addReq.DictType, 0).Limit(1).First(&common.CommonDictType{}); r.RowsAffected > 0 {
		return response.AssertArgumentError.Make("字典类型已存在！")
	}
	var dt common.CommonDictType
	response.Copy(&dt, addReq)
	adminCode := config.UserConfig.GetUserCode(c)
	dt.CreateUserCode = adminCode
	dt.UpdateUserCode = adminCode
	dt.Code = util.GetInstance().Generate32BitStringCode()
	err := dtSrv.db.Create(&dt).Error
	e = response.CheckErr(err, "Add Create err")
	return
}

// Edit 字典类型编辑
func (dtSrv settingDictTypeService) Edit(c *gin.Context, editReq req.CommonSettingDictTypeEditReq) (e error) {
	err := dtSrv.db.Where("id = ? AND is_delete = ?", editReq.ID, 0).Limit(1).First(&common.CommonDictType{}).Error
	if e = response.CheckErrDBNotRecord(err, "字典类型不存在！"); e != nil {
		return
	}
	if e = response.CheckErr(err, "Edit First err"); e != nil {
		return
	}
	if r := dtSrv.db.Where("id != ? AND dict_name = ? AND is_delete = ?", editReq.ID, editReq.DictName, 0).Limit(1).First(&common.CommonDictType{}); r.RowsAffected > 0 {
		return response.AssertArgumentError.Make("字典名称已存在！")
	}
	if r := dtSrv.db.Where("id != ? AND dict_type = ? AND is_delete = ?", editReq.ID, editReq.DictType, 0).Limit(1).First(&common.CommonDictType{}); r.RowsAffected > 0 {
		return response.AssertArgumentError.Make("字典类型已存在！")
	}
	updates := map[string]interface{}{
		"dict_name":      editReq.DictName,
		"dict_type":      editReq.DictType,
		"dict_remark":    editReq.DictRemark,
		"dict_status":    editReq.DictStatus, // 现在 status=0 会被正确更新
		"UpdateUserCode": config.UserConfig.GetUserCode(c),
	}
	err = dtSrv.db.Model(&common.CommonDictType{}).Where("id = ?", editReq.ID).Updates(updates).Error
	e = response.CheckErr(err, "Edit Updates err")
	return

}

// Del 字典类型删除
func (dtSrv settingDictTypeService) Del(c *gin.Context, delReq req.CommonSettingDictTypeDelReq) (e error) {
	err := dtSrv.db.Model(&common.CommonDictType{}).Where("id IN ?", delReq.Ids).Updates(
		common.CommonDictType{IsDelete: 1, DeleteTime: time.Now(), UpdateUserCode: config.UserConfig.GetUserCode(c)}).Error
	return response.CheckErr(err, "Del Update err")
}
