package user

import (
	"inuang/apps/api/models/user"
	"inuang/core/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type IUserRoleUserService interface {
	GetRoleCodesByUserCode(c *gin.Context, userCode string) (res []string, e error)
}

// NewUserRoleUserService 初始化
func NewUserRoleUserService(db *gorm.DB) IUserRoleUserService {
	return &userRoleUserService{db: db}
}

// userRoleUserService 系统角色用户服务实现类
type userRoleUserService struct {
	db *gorm.DB
}

func (srv userRoleUserService) GetRoleCodesByUserCode(c *gin.Context, userCode string) (res []string, err error) {
	var userRoleUsers []user.UserRoleUser
	err = srv.db.Where("user_code = ?", userCode).Find(&userRoleUsers).Error
	if err = response.CheckErr(err, "Self Find userRoleUsers err"); err != nil {
		return
	}
	if len(userRoleUsers) > 0 {
		for _, userRoleUser := range userRoleUsers {
			res = append(res, userRoleUser.RoleCode)
		}
	}
	return
}
