package user

import (
	"inuang/apps/api/models/user"
	"inuang/apps/api/schemas/req"
	"inuang/apps/api/schemas/resp"
	"inuang/config"
	"inuang/core/response"
	"inuang/util"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type IUserAdminDeptService interface {
	All(c *gin.Context) (res []resp.UserAdminDeptResp, e error)
	List(c *gin.Context, listReq req.UserAdminDeptListReq) (mapList []interface{}, e error)
	Detail(c *gin.Context, code string) (res resp.UserAdminDeptResp, e error)
	Add(c *gin.Context, addReq req.UserAdminDeptAddReq) (e error)
	Edit(c *gin.Context, editReq req.UserAdminDeptEditReq) (e error)
	Del(c *gin.Context, code string) (e error)
}

// NewUserAdminDeptService 初始化
func NewUserAdminDeptService(db *gorm.DB) IUserAdminDeptService {
	return &userAdminDeptService{db: db}
}

// userAdminDeptService 系统部门服务实现类
type userAdminDeptService struct {
	db *gorm.DB
}

// All 部门所有
func (deptSrv userAdminDeptService) All(c *gin.Context) (res []resp.UserAdminDeptResp, e error) {
	var depts []user.UserAdminDept
	err := deptSrv.db.Where("pid > ? AND is_delete = ?", 0, 0).Order("sort desc, id desc").Find(&depts).Error
	if e = response.CheckErr(err, "All Find err"); e != nil {
		return
	}
	res = []resp.UserAdminDeptResp{}
	response.Copy(&res, depts)
	return
}

// List 部门列表
func (deptSrv userAdminDeptService) List(c *gin.Context, listReq req.UserAdminDeptListReq) (mapList []interface{}, e error) {
	deptModel := deptSrv.db.Where("is_delete = ?", 0)
	if listReq.Name != "" {
		deptModel = deptModel.Where("name like ?", "%"+listReq.Name+"%")
	}
	if listReq.IsStop >= 0 {
		deptModel = deptModel.Where("is_stop = ?", listReq.IsStop)
	}
	var depts []user.UserAdminDept
	err := deptModel.Order("sort desc, id desc").Find(&depts).Error
	if e = response.CheckErr(err, "List Find err"); e != nil {
		return
	}
	deptResps := []resp.UserAdminDeptResp{}
	response.Copy(&deptResps, depts)
	mapList = util.ArrayUtil.ListToTree(
		util.ConvertUtil.StructsToMaps(deptResps), "code", "parentCode", "children")
	return
}

// Detail 部门详情
func (deptSrv userAdminDeptService) Detail(c *gin.Context, code string) (res resp.UserAdminDeptResp, e error) {
	var dept user.UserAdminDept
	err := deptSrv.db.Where("code = ? AND is_delete = ?", code, 0).Limit(1).First(&dept).Error
	if e = response.CheckErrDBNotRecord(err, "部门已不存在!"); e != nil {
		return
	}
	if e = response.CheckErr(err, "Detail First err"); e != nil {
		return
	}
	response.Copy(&res, dept)
	return
}

// Add 部门新增
func (deptSrv userAdminDeptService) Add(c *gin.Context, addReq req.UserAdminDeptAddReq) (e error) {
	if addReq.ParentCode == "" {
		r := deptSrv.db.Where("parent_code = ? AND is_delete = ?", "", 0).Limit(1).Find(&user.UserAdminDept{})
		if e = response.CheckErr(r.Error, "Add Find err"); e != nil {
			return
		}
		if r.RowsAffected > 0 {
			return response.AssertArgumentError.Make("顶级部门只允许有一个!")
		}
	}
	var dept user.UserAdminDept
	response.Copy(&dept, addReq)

	adminCode := config.UserConfig.GetUserCode(c)
	dept.CreateUserCode = adminCode
	dept.UpdateUserCode = adminCode
	dept.Code = util.GetInstance().Generate32BitStringCode()
	err := deptSrv.db.Create(&dept).Error
	e = response.CheckErr(err, "Add Create err")
	return
}

// Edit 部门编辑
func (deptSrv userAdminDeptService) Edit(c *gin.Context, editReq req.UserAdminDeptEditReq) (e error) {
	var dept user.UserAdminDept
	err := deptSrv.db.Where("code = ? AND is_delete = ?", editReq.Code, 0).Limit(1).First(&dept).Error
	// 校验
	if e = response.CheckErrDBNotRecord(err, "部门不存在!"); e != nil {
		return
	}
	if e = response.CheckErr(err, "Edit First err"); e != nil {
		return
	}
	if dept.ParentCode == "" && editReq.ParentCode != "" {
		return response.AssertArgumentError.Make("顶级部门不能修改上级!")
	}
	if editReq.ParentCode == dept.Code {
		return response.AssertArgumentError.Make("上级菜单不能是自己!")
	}
	response.Copy(&dept, editReq)
	updateMap := map[string]interface{}{
		"parent_code":      editReq.ParentCode,
		"name":             editReq.Name,
		"duty":             editReq.Duty,
		"mobile":           editReq.Mobile,
		"sort":             editReq.Sort,
		"is_stop":          editReq.IsStop,
		"update_user_code": config.UserConfig.GetUserCode(c),
	}
	err = deptSrv.db.Model(&dept).Updates(updateMap).Error
	e = response.CheckErr(err, "Edit Updates err")
	return
}

// Del 部门删除
func (deptSrv userAdminDeptService) Del(c *gin.Context, code string) (e error) {
	var dept user.UserAdminDept
	err := deptSrv.db.Where("code = ? AND is_delete = ?", code, 0).Limit(1).First(&dept).Error
	// 校验
	if e = response.CheckErrDBNotRecord(err, "部门不存在!"); e != nil {
		return
	}
	if e = response.CheckErr(err, "Del First err"); e != nil {
		return
	}
	if dept.ParentCode == "" {
		return response.AssertArgumentError.Make("顶级部门不能删除!")
	}
	r := deptSrv.db.Where("parent_code = ? AND is_delete = ?", code, 0).Limit(1).Find(&user.UserAdminDept{})
	if e = response.CheckErr(r.Error, "Del Find dept err"); e != nil {
		return
	}
	if r.RowsAffected > 0 {
		return response.AssertArgumentError.Make("请先删除子级部门!")
	}
	r = deptSrv.db.Where("dept_code = ? AND is_delete = ?", code, 0).Limit(1).Find(&user.User{})
	if e = response.CheckErr(r.Error, "Del Find apps err"); e != nil {
		return
	}
	if r.RowsAffected > 0 {
		return response.AssertArgumentError.Make("该部门已被管理员使用,请先移除!")
	}
	dept.IsDelete = 1
	dept.DeleteTime = time.Now()
	dept.UpdateUserCode = config.UserConfig.GetUserCode(c)
	err = deptSrv.db.Save(&dept).Error
	e = response.CheckErr(err, "Del Save err")
	return
}
