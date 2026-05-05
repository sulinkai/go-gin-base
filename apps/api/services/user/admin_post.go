package user

import (
	"inuang/apps/api/models/user"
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

type IUserAdminPostService interface {
	All(c *gin.Context) (res []resp.UserAdminPostResp, e error)
	List(c *gin.Context, page request.PageReq, listReq req.UserAdminPostListReq) (res response.PageResp, e error)
	Detail(c *gin.Context, code string) (res resp.UserAdminPostResp, e error)
	Add(c *gin.Context, addReq req.UserAdminPostAddReq) (e error)
	Edit(c *gin.Context, editReq req.UserAdminPostEditReq) (e error)
	Del(c *gin.Context, code string) (e error)
}

// NewUserAdminPostService 初始化
func NewUserAdminPostService(db *gorm.DB) IUserAdminPostService {
	return &userAdminPostService{db: db}
}

// userAdminPostService 系统岗位服务实现类
type userAdminPostService struct {
	db *gorm.DB
}

// All 岗位所有
func (postSrv userAdminPostService) All(c *gin.Context) (res []resp.UserAdminPostResp, e error) {
	var posts []user.UserAdminPost
	err := postSrv.db.Where("is_delete = ?", 0).Order("sort desc, id desc").Find(&posts).Error
	if e = response.CheckErr(err, "All Find err"); e != nil {
		return
	}
	res = []resp.UserAdminPostResp{}
	response.Copy(&res, posts)
	return
}

// List 岗位列表
func (postSrv userAdminPostService) List(c *gin.Context, page request.PageReq, listReq req.UserAdminPostListReq) (res response.PageResp, e error) {
	// 分页信息
	limit := page.PageSize
	offset := page.PageSize * (page.PageNo - 1)
	// 查询
	postModel := postSrv.db.Model(&user.UserAdminPost{}).Where("is_delete = ?", 0)
	if listReq.Key != "" {
		postModel = postModel.Where("`key` like ?", "%"+listReq.Key+"%")
	}
	if listReq.Name != "" {
		postModel = postModel.Where("name like ?", "%"+listReq.Name+"%")
	}
	if listReq.IsStop >= 0 {
		postModel = postModel.Where("is_stop = ?", listReq.IsStop)
	}
	// 总数
	var count int64
	err := postModel.Count(&count).Error
	if e = response.CheckErr(err, "List Count err"); e != nil {
		return
	}
	// 数据
	var posts []user.UserAdminPost
	err = postModel.Limit(limit).Offset(offset).Order("id desc").Find(&posts).Error
	if e = response.CheckErr(err, "List Find err"); e != nil {
		return
	}
	postResps := []resp.UserAdminPostResp{}
	response.Copy(&postResps, posts)
	return response.PageResp{
		PageNo:   page.PageNo,
		PageSize: page.PageSize,
		Count:    count,
		Lists:    postResps,
	}, nil
}

// Detail 部门详情
func (postSrv userAdminPostService) Detail(c *gin.Context, code string) (res resp.UserAdminPostResp, e error) {
	var post user.UserAdminPost
	err := postSrv.db.Where("code = ? AND is_delete = ?", code, 0).Limit(1).First(&post).Error
	if e = response.CheckErrDBNotRecord(err, "岗位不存在!"); e != nil {
		return
	}
	if e = response.CheckErr(err, "Detail First err"); e != nil {
		return
	}
	response.Copy(&res, post)
	return
}

// Add 部门新增
func (postSrv userAdminPostService) Add(c *gin.Context, addReq req.UserAdminPostAddReq) (e error) {
	r := postSrv.db.Where("(code = ? OR name = ?) AND is_delete = ?", addReq.Key, addReq.Name, 0).Limit(1).Find(&user.UserAdminPost{})
	if e = response.CheckErr(r.Error, "Add Find err"); e != nil {
		return
	}
	if r.RowsAffected > 0 {
		return response.AssertArgumentError.Make("该岗位已存在!")
	}
	var post user.UserAdminPost
	response.Copy(&post, addReq)
	adminCode := config.UserConfig.GetUserCode(c)
	post.CreateUserCode = adminCode
	post.UpdateUserCode = adminCode
	post.Code = util.GetInstance().Generate32BitStringCode()
	err := postSrv.db.Create(&post).Error
	e = response.CheckErr(err, "Add Create err")
	return
}

// Edit 部门编辑
func (postSrv userAdminPostService) Edit(c *gin.Context, editReq req.UserAdminPostEditReq) (e error) {
	var post user.UserAdminPost
	err := postSrv.db.Where("code = ? AND is_delete = ?", editReq.Code, 0).Limit(1).First(&post).Error
	// 校验
	if e = response.CheckErrDBNotRecord(err, "岗位不存在!"); e != nil {
		return
	}
	if e = response.CheckErr(err, "Edit First err"); e != nil {
		return
	}
	r := postSrv.db.Where("(code = ? OR name = ?) AND code != ? AND is_delete = ?", editReq.Key, editReq.Name, editReq.Code, 0).Limit(1).Find(&user.UserAdminPost{})
	if e = response.CheckErr(r.Error, "Edit Find err"); e != nil {
		return
	}
	if r.RowsAffected > 0 {
		return response.AssertArgumentError.Make("该岗位已存在!")
	}
	// 更新
	updateMap := map[string]interface{}{
		"key":              editReq.Key,
		"name":             editReq.Name,
		"remarks":          editReq.Remarks,
		"sort":             editReq.Sort,
		"is_stop":          editReq.IsStop,
		"update_user_code": config.UserConfig.GetUserCode(c),
	}
	err = postSrv.db.Model(&post).Where("code = ?", editReq.Code).Updates(updateMap).Error
	e = response.CheckErr(err, "Edit Updates err")
	return
}

// Del 部门删除
func (postSrv userAdminPostService) Del(c *gin.Context, code string) (e error) {
	var post user.UserAdminPost
	err := postSrv.db.Where("code = ? AND is_delete = ?", code, 0).Limit(1).First(&post).Error
	// 校验
	if e = response.CheckErrDBNotRecord(err, "部门不存在!"); e != nil {
		return
	}
	if e = response.CheckErr(err, "Del First err"); e != nil {
		return
	}
	r := postSrv.db.Where("post_code = ? AND is_delete = ?", code, 0).Limit(1).Find(&user.UserAdmin{})
	if e = response.CheckErr(r.Error, "Del Find err"); e != nil {
		return
	}
	if r.RowsAffected > 0 {
		return response.AssertArgumentError.Make("该岗位已被管理员使用,请先移除!")
	}
	post.IsDelete = 1
	post.DeleteTime = time.Now()
	post.UpdateUserCode = config.UserConfig.GetUserCode(c)
	err = postSrv.db.Save(&post).Error
	e = response.CheckErr(err, "Del Save err")
	return
}
