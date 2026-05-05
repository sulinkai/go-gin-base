package user

import (
	"fmt"
	"inuang/apps/api/models/user"
	"inuang/apps/api/schemas/req"
	"inuang/apps/api/schemas/resp"
	"inuang/core"
	"inuang/core/request"
	"inuang/core/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type IUserLogsServer interface {
	Operate(c *gin.Context, page request.PageReq, logReq req.UserLogOperateReq) (res response.PageResp, e error)
	LoginLog(c *gin.Context, page request.PageReq, logReq req.UserLoginLogReq) (res response.PageResp, e error)
}

// NewUserLogsServer 初始化
func NewUserLogsServer(db *gorm.DB) IUserLogsServer {
	return &userLogsServer{db: db}
}

// userLogsServer 系统日志服务实现类
type userLogsServer struct {
	db *gorm.DB
}

// Operate 系统操作日志
func (logSrv userLogsServer) Operate(c *gin.Context, page request.PageReq, logReq req.UserLogOperateReq) (res response.PageResp, e error) {
	// 分页信息
	limit := page.PageSize
	offset := page.PageSize * (page.PageNo - 1)
	// 查询
	logTbName := core.DBTableName(&user.UserLog{})
	adminTbName := core.DBTableName(&user.User{})
	logModel := logSrv.db.Table(logTbName + " AS log").Joins(
		fmt.Sprintf("LEFT JOIN %s AS apps ON log.user_code = apps.code", adminTbName)).Select(
		"log.*, apps.username, apps.nickname")
	// 条件
	if logReq.Title != "" {
		logModel = logModel.Where("title like ?", "%"+logReq.Title+"%")
	}
	if logReq.Username != "" {
		logModel = logModel.Where("username like ?", "%"+logReq.Username+"%")
	}
	if logReq.Ip != "" {
		logModel = logModel.Where("ip like ?", "%"+logReq.Ip+"%")
	}
	if logReq.Type != "" {
		logModel = logModel.Where("type = ?", logReq.Type)
	}
	if logReq.Status > 0 {
		logModel = logModel.Where("status = ?", logReq.Status)
	}
	if logReq.Url != "" {
		logModel = logModel.Where("url = ?", logReq.Url)
	}
	if !logReq.StartTime.IsZero() {
		logModel = logModel.Where("log.create_time >= ?", logReq.StartTime)
	}
	if !logReq.EndTime.IsZero() {
		logModel = logModel.Where("log.create_time <= ?", logReq.EndTime)
	}
	// 总数
	var count int64
	err := logModel.Count(&count).Error
	if e = response.CheckErr(err, "Operate Count err"); e != nil {
		return
	}
	// 数据
	var logResp []resp.UserAdminLogOperateResp
	err = logModel.Limit(limit).Offset(offset).Order("id desc").Find(&logResp).Error
	if e = response.CheckErr(err, "Operate Find err"); e != nil {
		return
	}
	return response.PageResp{
		PageNo:   page.PageNo,
		PageSize: page.PageSize,
		Count:    count,
		Lists:    logResp,
	}, nil
}

// LoginLog 系统登录日志
func (logSrv userLogsServer) LoginLog(c *gin.Context, page request.PageReq, logReq req.UserLoginLogReq) (res response.PageResp, e error) {
	// 分页信息
	limit := page.PageSize
	offset := page.PageSize * (page.PageNo - 1)
	// 查询
	logModel := logSrv.db.Model(&user.UserLoginLog{})
	// 条件
	if logReq.Username != "" {
		logModel = logModel.Where("username like ?", "%"+logReq.Username+"%")
	}
	if logReq.Status > 0 {
		logModel = logModel.Where("status = ?", logReq.Status)
	}
	if !logReq.StartTime.IsZero() {
		logModel = logModel.Where("create_time >= ?", logReq.StartTime.Unix())
	}
	if !logReq.EndTime.IsZero() {
		logModel = logModel.Where("create_time <= ?", logReq.EndTime.Unix())
	}
	// 总数
	var count int64
	err := logModel.Count(&count).Error
	if e = response.CheckErr(err, "Login Count err"); e != nil {
		return
	}
	// 数据
	var logResp []resp.UserLoginLogResp
	err = logModel.Limit(limit).Offset(offset).Order("id desc").Find(&logResp).Error
	if e = response.CheckErr(err, "Login Find err"); e != nil {
		return
	}
	return response.PageResp{
		PageNo:   page.PageNo,
		PageSize: page.PageSize,
		Count:    count,
		Lists:    logResp,
	}, nil
}
