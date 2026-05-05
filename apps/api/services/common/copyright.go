package common

import (
	"inuang/apps/api/schemas/req"
	"inuang/core/response"
	"inuang/util"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ISettingCopyrightService interface {
	Detail(c *gin.Context) (res []map[string]interface{}, e error)
	Save(c *gin.Context, cReqs []req.CommonSettingCopyrightItemReq) (e error)
}

// NewSettingCopyrightService 初始化
func NewSettingCopyrightService(db *gorm.DB) ISettingCopyrightService {
	return &settingCopyrightService{db: db}
}

// settingCopyrightService 网站备案服务实现类
type settingCopyrightService struct {
	db *gorm.DB
}

// Detail 获取网站备案信息
func (cSrv settingCopyrightService) Detail(c *gin.Context) (res []map[string]interface{}, e error) {
	data, err := util.ConfigUtil.GetVal(c, cSrv.db, "website", "copyright", "[]")
	if e = response.CheckErr(err, "Detail GetVal err"); e != nil {
		return
	}
	e = response.CheckErr(util.ToolsUtil.JsonToObj(data, &res), "Detail JsonToObj err")
	return
}

// Save 保存网站备案信息
func (cSrv settingCopyrightService) Save(c *gin.Context, cReqs []req.CommonSettingCopyrightItemReq) (e error) {
	json, err := util.ToolsUtil.ObjToJson(cReqs)
	if e = response.CheckErr(err, "Save ObjToJson err"); e != nil {
		return
	}
	err = util.ConfigUtil.Set(c, cSrv.db, "website", "copyright", json)
	e = response.CheckErr(err, "Save Set err")
	return
}
