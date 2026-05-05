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

type ISettingDictDataService interface {
	All(c *gin.Context, allReq req.CommonSettingDictDataListReq) (res []resp.CommonSettingDictDataResp, e error)
	List(c *gin.Context, page request.PageReq, listReq req.CommonSettingDictDataListReq) (res response.PageResp, e error)
	Detail(c *gin.Context, id uint) (res resp.CommonSettingDictDataResp, e error)
	Add(c *gin.Context, addReq req.CommonSettingDictDataAddReq) (e error)
	Edit(c *gin.Context, editReq req.CommonSettingDictDataEditReq) (e error)
	Del(c *gin.Context, delReq req.CommonSettingDictDataDelReq) (e error)
}

// NewSettingDictDataService 初始化
func NewSettingDictDataService(db *gorm.DB) ISettingDictDataService {
	return &settingDictDataService{db: db}
}

// settingDictDataService 字典数据服务实现类
type settingDictDataService struct {
	db *gorm.DB
}

// All 字典数据所有
func (ddSrv settingDictDataService) All(c *gin.Context, allReq req.CommonSettingDictDataListReq) (res []resp.CommonSettingDictDataResp, e error) {
	var dictType common.CommonDictData
	err := ddSrv.db.Where("dict_type = ? AND is_delete = ?", allReq.DictType, 0).Limit(1).First(&dictType).Error
	if e = response.CheckErrDBNotRecord(err, "该字典类型不存在！"); e != nil {
		return
	}
	if e = response.CheckErr(err, "All First err"); e != nil {
		return
	}
	ddModel := ddSrv.db.Where("type_id = ? AND is_delete = ?", dictType.ID, 0)
	if allReq.Name != "" {
		ddModel = ddModel.Where("name like ?", "%"+allReq.Name+"%")
	}
	if allReq.Value != "" {
		ddModel = ddModel.Where("value like ?", "%"+allReq.Value+"%")
	}
	if allReq.Status >= 0 {
		ddModel = ddModel.Where("status = ?", allReq.Status)
	}
	var dictDatas []common.CommonDictData
	err = ddModel.Order("id desc").Find(&dictDatas).Error
	if e = response.CheckErr(err, "All Find err"); e != nil {
		return
	}
	res = []resp.CommonSettingDictDataResp{}
	response.Copy(&res, dictDatas)
	return
}

// List 字典数据列表
func (ddSrv settingDictDataService) List(c *gin.Context, page request.PageReq, listReq req.CommonSettingDictDataListReq) (res response.PageResp, e error) {
	limit := page.PageSize
	offset := page.PageSize * (page.PageNo - 1)
	var dictType common.CommonDictType
	err := ddSrv.db.Where("dict_type = ? AND is_delete = ?", listReq.DictType, 0).Limit(1).First(&dictType).Error
	if e = response.CheckErrDBNotRecord(err, "该字典类型不存在！"); e != nil {
		return
	}
	if e = response.CheckErr(err, "List First err"); e != nil {
		return
	}
	ddModel := ddSrv.db.Model(&common.CommonDictData{}).Where("type_id = ? AND is_delete = ?", dictType.ID, 0)
	if listReq.Name != "" {
		ddModel = ddModel.Where("name like ?", "%"+listReq.Name+"%")
	}
	if listReq.Value != "" {
		ddModel = ddModel.Where("value like ?", "%"+listReq.Value+"%")
	}
	if listReq.Status >= 0 {
		ddModel = ddModel.Where("status = ?", listReq.Status)
	}
	var count int64
	e = ddModel.Count(&count).Error
	if e = response.CheckErr(err, "List Count err"); e != nil {
		return
	}
	var dds []common.CommonDictData
	err = ddModel.Limit(limit).Offset(offset).Order("id desc").Find(&dds).Error
	if e = response.CheckErr(err, "List Find err"); e != nil {
		return
	}
	dtResp := []resp.CommonSettingDictDataResp{}
	response.Copy(&dtResp, dds)
	return response.PageResp{
		PageNo:   page.PageNo,
		PageSize: page.PageSize,
		Count:    count,
		Lists:    dtResp,
	}, nil
}

// Detail 字典数据详情
func (ddSrv settingDictDataService) Detail(c *gin.Context, id uint) (res resp.CommonSettingDictDataResp, e error) {
	var dd common.CommonDictData
	err := ddSrv.db.Where("id = ? AND is_delete = ?", id, 0).Limit(1).First(&dd).Error
	if e = response.CheckErrDBNotRecord(err, "字典数据不存在！"); e != nil {
		return
	}
	if e = response.CheckErr(err, "Detail First err"); e != nil {
		return
	}
	response.Copy(&res, dd)
	return
}

// Add 字典数据新增
func (ddSrv settingDictDataService) Add(c *gin.Context, addReq req.CommonSettingDictDataAddReq) (e error) {
	if r := ddSrv.db.Where("name = ? AND is_delete = ?", addReq.Name, 0).Limit(1).First(&common.CommonDictData{}); r.RowsAffected > 0 {
		return response.AssertArgumentError.Make("字典数据已存在！")
	}
	var dd common.CommonDictData
	response.Copy(&dd, addReq)
	adminCode := config.UserConfig.GetUserCode(c)
	dd.CreateUserCode = adminCode
	dd.UpdateUserCode = adminCode
	dd.Code = util.GetInstance().Generate32BitStringCode()
	err := ddSrv.db.Create(&dd).Error
	e = response.CheckErr(err, "Add Create err")
	return
}

// Edit 字典数据编辑
func (ddSrv settingDictDataService) Edit(c *gin.Context, editReq req.CommonSettingDictDataEditReq) (e error) {
	err := ddSrv.db.Where("id = ? AND is_delete = ?", editReq.ID, 0).Limit(1).First(&common.CommonDictData{}).Error
	if e = response.CheckErrDBNotRecord(err, "字典数据不存在！"); e != nil {
		return
	}
	if e = response.CheckErr(err, "Edit First err"); e != nil {
		return
	}
	if r := ddSrv.db.Where("id != ? AND name = ? AND is_delete = ?", editReq.ID, editReq.Name, 0).Limit(1).First(&common.CommonDictData{}); r.RowsAffected > 0 {
		return response.AssertArgumentError.Make("字典数据已存在！")
	}
	updates := map[string]interface{}{
		"type_id":        editReq.TypeId,
		"name":           editReq.Name,
		"value":          editReq.Value,
		"remark":         editReq.Remark,
		"sort":           editReq.Sort,
		"status":         editReq.Status, // 现在 status=0 会被正确更新
		"UpdateUserCode": config.UserConfig.GetUserCode(c),
	}
	err = ddSrv.db.Model(&common.CommonDictData{}).Where("id = ?", editReq.ID).Updates(updates).Error
	e = response.CheckErr(err, "Edit Updates err")
	return
}

// Del 字典数据删除
func (ddSrv settingDictDataService) Del(c *gin.Context, delReq req.CommonSettingDictDataDelReq) (e error) {
	err := ddSrv.db.Model(&common.CommonDictData{}).Where("id IN ?", delReq.Ids).Updates(
		common.CommonDictData{IsDelete: 1, DeleteTime: time.Now(), UpdateUserCode: config.UserConfig.GetUserCode(c)}).Error
	return response.CheckErr(err, "Del Update err")
}
