package user

import (
	"errors"
	"inuang/apps/api/models/user"
	"inuang/apps/api/schemas/req"
	"inuang/apps/api/schemas/resp"
	"inuang/config"
	"inuang/core"
	"inuang/core/response"
	"inuang/util"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type IUserLoginService interface {
	Login(c *gin.Context, req *req.UserLoginReq) (res resp.UserLoginResp, e error)
	Logout(c *gin.Context, req *req.UserLogoutReq) (e error)
	RecordLoginLog(c *gin.Context, adminCode string, username string, errStr string) (e error)
}

// NewUserLoginService 初始化
func NewUserLoginService(db *gorm.DB, userSrv IUserService) IUserLoginService {
	return &userLoginService{db: db, userSrv: userSrv}
}

// userLoginService 系统登录服务实现类
type userLoginService struct {
	db      *gorm.DB
	userSrv IUserService
}

// Login 登录
func (loginSrv userLoginService) Login(c *gin.Context, req *req.UserLoginReq) (res resp.UserLoginResp, e error) {
	sysAdmin, err := loginSrv.userSrv.FindByUsername(c, req.Username)
	if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
		if e = loginSrv.RecordLoginLog(c, "", req.Username, response.LoginAccountError.Msg()); e != nil {
			return
		}
		e = response.LoginAccountError
		return
	} else if err != nil {
		core.Logger.Errorf("Login FindByUsername err: err=[%+v]", err)
		if e = loginSrv.RecordLoginLog(c, "", req.Username, response.Failed.Msg()); e != nil {
			return
		}
		e = response.Failed
		return
	}
	if sysAdmin.IsDelete == 1 {
		if e = loginSrv.RecordLoginLog(c, "", req.Username, response.LoginAccountError.Msg()); e != nil {
			return
		}
		e = response.LoginAccountError
		return
	}
	if sysAdmin.IsDisable == 1 {
		if e = loginSrv.RecordLoginLog(c, sysAdmin.Code, req.Username, response.LoginDisableError.Msg()); e != nil {
			return
		}
		e = response.LoginDisableError
		return
	}
	if !util.ToolsUtil.CheckBcrypt(req.Password, sysAdmin.Password) {
		if e = loginSrv.RecordLoginLog(c, sysAdmin.Code, req.Username, response.LoginAccountError.Msg()); e != nil {
			return
		}
		e = response.LoginAccountError
		return
	}
	defer func() {
		if r := recover(); r != nil {
			switch r.(type) {
			// 自定义类型
			case response.RespType:
				panic(r)
			// 其他类型
			default:
				core.Logger.Errorf("stacktrace from panic: %+v\n%s", r, string(debug.Stack()))
				loginSrv.RecordLoginLog(c, sysAdmin.Code, req.Username, response.Failed.Msg())
				panic(response.Failed)
			}
		}
	}()
	token, err := util.JwtUtil.GenerateToken(sysAdmin)
	if err != nil {
		if e = loginSrv.RecordLoginLog(c, sysAdmin.Code, req.Username, response.SystemError.Msg()); e != nil {
			return
		}
		e = response.SystemError
		return
	}
	adminCodeStr := sysAdmin.Code

	//非多处登录
	if sysAdmin.IsMultipoint == 0 {
		sysAdminSetKey := config.UserConfig.UserTokenSet + adminCodeStr
		ts := util.RedisUtil.SGet(sysAdminSetKey)
		if len(ts) > 0 {
			var keys []string
			for _, t := range ts {
				keys = append(keys, t)
			}
			util.RedisUtil.Del(keys...)
		}
		util.RedisUtil.Del(sysAdminSetKey)
		util.RedisUtil.SSet(sysAdminSetKey, token)
	}

	// 缓存登录信息
	util.RedisUtil.Set(config.UserConfig.UserTokenKey+token, adminCodeStr, 7200)
	loginSrv.userSrv.CacheAdminUserByUid(c, sysAdmin.ID)

	// 更新登录信息
	err = loginSrv.db.Model(&sysAdmin).Updates(
		user.User{LastLoginIp: c.ClientIP(), LastLoginTime: time.Now()}).Error
	if err != nil {
		if e = loginSrv.RecordLoginLog(c, sysAdmin.Code, req.Username, response.SystemError.Msg()); e != nil {
			return
		}
		if e = response.CheckErr(err, "Login Updates err"); e != nil {
			return
		}
	}
	// 记录登录日志
	if e = loginSrv.RecordLoginLog(c, sysAdmin.Code, req.Username, ""); e != nil {
		return
	}
	// 返回登录信息
	return resp.UserLoginResp{Token: token}, nil
}

// Logout 退出
func (loginSrv userLoginService) Logout(c *gin.Context, req *req.UserLogoutReq) (e error) {
	util.RedisUtil.Del(config.UserConfig.UserTokenKey + req.Token)
	return
}

// RecordLoginLog 记录登录日志
func (loginSrv userLoginService) RecordLoginLog(c *gin.Context, adminCode string, username string, errStr string) (e error) {
	ua := core.UAParser.Parse(c.GetHeader("user-agent"))
	var status uint8
	if errStr == "" {
		status = 1
	}
	Code := util.GetInstance().Generate32BitStringCode()
	err := loginSrv.db.Create(&user.UserLoginLog{
		Code:     Code,
		UserCode: adminCode, Username: username, Ip: c.ClientIP(), Os: ua.Os.Family,
		Browser: ua.UserAgent.Family, Status: status, CreateUserCode: adminCode, UpdateUserCode: adminCode}).Error
	e = response.CheckErr(err, "RecordLoginLog Create err")
	return
}
