package util

import (
	"errors"
	"inuang/apps/api/models/common"
	"inuang/config"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var ConfigUtil = configUtil{}

// convertUtil 数据库配置操作工具
type configUtil struct{}

// Get 根据类型和名称获取配置字典
func (cu configUtil) Get(c *gin.Context, db *gorm.DB, cnfType string, names ...string) (data map[string]string, err error) {
	chain := db.Where("type = ?", cnfType)
	if len(names) > 0 {
		chain.Where("name = ?", names[0])
	}
	var configs []common.CommonSystemConfig
	err = chain.Find(&configs).Error
	if err != nil {
		return nil, err
	}
	data = make(map[string]string)
	for i := 0; i < len(configs); i++ {
		data[configs[i].Name] = configs[i].Value
	}
	return data, nil
}

// GetVal 根据类型和名称获取配置值
func (cu configUtil) GetVal(c *gin.Context, db *gorm.DB, cnfType string, name string, defaultVal string) (data string, err error) {
	config, err := cu.Get(c, db, cnfType, name)
	if err != nil {
		return data, err
	}
	data, ok := config[name]
	if !ok {
		data = defaultVal
	}
	return data, nil
}

// GetMap 根据类型和名称获取配置值(Json字符串转dict)
func (cu configUtil) GetMap(c *gin.Context, db *gorm.DB, cnfType string, name string) (data map[string]string, err error) {
	val, err := cu.GetVal(c, db, cnfType, name, "")
	if err != nil {
		return data, err
	}
	if val == "" {
		return map[string]string{}, nil
	}
	err = ToolsUtil.JsonToObj(val, &data)
	return data, err
}

// Set 设置配置的值
func (cu configUtil) Set(c *gin.Context, db *gorm.DB, cnfType string, name string, val string) (err error) {
	var systemConfig common.CommonSystemConfig
	err = db.Where("type = ? AND name = ?", cnfType, name).First(&systemConfig).Error
	if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
		adminCode := config.UserConfig.GetUserCode(c)
		systemConfig.CreateUserCode = adminCode
		systemConfig.UpdateUserCode = adminCode
		systemConfig.Code = GetInstance().Generate32BitStringCode()
		if err = db.Create(&systemConfig).Error; err != nil {
			return err
		}
		return nil
	} else if err != nil {
		return err
	}
	// 推荐的更新多个字段方法
	if err = db.Model(&systemConfig).Updates(map[string]interface{}{
		"value":            val,
		"update_user_code": config.UserConfig.GetUserCode(c),
		// 可以继续添加其他字段
	}).Error; err != nil {
		return err
	}
	return nil
}
