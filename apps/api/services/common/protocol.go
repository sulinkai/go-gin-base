package common

import (
	"inuang/apps/api/schemas/req"
	"inuang/core/response"
	"inuang/util"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ISettingProtocolService interface {
	Detail(c *gin.Context) (res map[string]interface{}, e error)
	Save(c *gin.Context, pReq req.CommonSettingProtocolReq) (e error)
}

// NewSettingProtocolService 初始化
func NewSettingProtocolService(db *gorm.DB) ISettingProtocolService {
	return &settingProtocolService{db: db}
}

// settingProtocolService 政策协议服务实现类
type settingProtocolService struct {
	db *gorm.DB
}

// Detail 获取政策协议信息
func (cSrv settingProtocolService) Detail(c *gin.Context) (res map[string]interface{}, e error) {
	defaultVal := `{"name":"","content":""}`
	json, err := util.ConfigUtil.GetVal(c, cSrv.db, "protocol", "service", defaultVal)
	if e = response.CheckErr(err, "Detail GetVal service err"); e != nil {
		return
	}
	var service map[string]interface{}
	if e = response.CheckErr(util.ToolsUtil.JsonToObj(json, &service), "Detail JsonToObj service err"); e != nil {
		return
	}
	json, err = util.ConfigUtil.GetVal(c, cSrv.db, "protocol", "privacy", defaultVal)
	if e = response.CheckErr(err, "Detail GetVal privacy err"); e != nil {
		return
	}
	var privacy map[string]interface{}
	if e = response.CheckErr(util.ToolsUtil.JsonToObj(json, &privacy), "Detail JsonToObj privacy err"); e != nil {
		return
	}
	return map[string]interface{}{
		"service": service,
		"privacy": privacy,
	}, nil
}

// Save 保存政策协议信息
func (cSrv settingProtocolService) Save(c *gin.Context, pReq req.CommonSettingProtocolReq) (e error) {
	serviceJson, err := util.ToolsUtil.ObjToJson(pReq.Service)
	if e = response.CheckErr(err, "Save ObjToJson services err"); e != nil {
		return
	}
	privacyJson, err := util.ToolsUtil.ObjToJson(pReq.Privacy)
	if e = response.CheckErr(err, "Save ObjToJson privacy err"); e != nil {
		return
	}
	err = util.ConfigUtil.Set(c, cSrv.db, "protocol", "service", serviceJson)
	if e = response.CheckErr(err, "Save Set services err"); e != nil {
		return
	}
	err = util.ConfigUtil.Set(c, cSrv.db, "protocol", "privacy", privacyJson)
	e = response.CheckErr(err, "Save Set privacy err")
	return
}
