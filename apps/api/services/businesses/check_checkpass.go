package businesses

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ICheckCheckpassService interface {
	CheckPass(c *gin.Context) (res any, e error)
}

// NewCheckCheckpassService 初始化
func NewCheckCheckpassService(db *gorm.DB) ICheckCheckpassService {
	return &CheckCheckpassService{db: db}
}

// CheckCheckpassService 定时检查服务实现类
type CheckCheckpassService struct {
	db *gorm.DB
}

// Detail 定时检查详情
func (srv CheckCheckpassService) CheckPass(c *gin.Context) (res any, e error) {
	data := map[string]interface{}{
		"msg":     "OK",
		"mode":    "0",
		"data":    "gin-base",
		"subCode": 200,
		"subMsg":  "OK",
	}
	return data, nil
}
