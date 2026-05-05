package common

import (
	"inuang/apps/api/models/common"
	"inuang/apps/api/schemas/req"
	"inuang/apps/api/schemas/resp"
	"inuang/config"
	"inuang/core/request"
	"inuang/core/response"
	"inuang/util"
	"path"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type IAlbumService interface {
	AlbumList(c *gin.Context, page request.PageReq, listReq req.CommonAlbumListReq) (res response.PageResp, e error)
	AlbumRename(c *gin.Context, id uint, name string) (e error)
	AlbumMove(c *gin.Context, ids []uint, cid int) (e error)
	AlbumAdd(c *gin.Context, addReq req.CommonAlbumAddReq) (res uint, e error)
	AlbumDel(c *gin.Context, ids []uint) (e error)
	CateList(c *gin.Context, listReq req.CommonCateListReq) (mapList []interface{}, e error)
	CateAdd(c *gin.Context, addReq req.CommonCateAddReq) (e error)
	CateRename(c *gin.Context, id uint, name string) (e error)
	CateDel(c *gin.Context, id uint) (e error)
}

// NewAlbumService 初始化
func NewAlbumService(db *gorm.DB) IAlbumService {
	return &albumService{db: db}
}

// albumService 相册服务实现类
type albumService struct {
	db *gorm.DB
}

// AlbumList 相册文件列表
func (albSrv albumService) AlbumList(c *gin.Context, page request.PageReq, listReq req.CommonAlbumListReq) (res response.PageResp, e error) {
	// 分页信息
	limit := page.PageSize
	offset := page.PageSize * (page.PageNo - 1)
	// 查询
	albumModel := albSrv.db.Model(&common.CommonAlbum{}).Where("is_delete = ?", 0)
	if listReq.Cid > 0 {
		albumModel = albumModel.Where("cid = ?", listReq.Cid)
	}
	if listReq.Name != "" {
		albumModel = albumModel.Where("name like ?", "%"+listReq.Name+"%")
	}
	if listReq.Type > 0 {
		albumModel = albumModel.Where("type = ?", listReq.Type)
	}
	// 总数
	var count int64
	err := albumModel.Count(&count).Error
	if e = response.CheckErr(err, "AlbumList Count err"); e != nil {
		return
	}
	// 数据
	var albums []common.CommonAlbum
	err = albumModel.Limit(limit).Offset(offset).Order("id desc").Find(&albums).Error
	if e = response.CheckErr(err, "AlbumList Find err"); e != nil {
		return
	}
	albumResps := []resp.CommonAlbumListResp{}
	response.Copy(&albumResps, albums)
	// TODO: engine默认local
	engine := "local"
	for i := 0; i < len(albumResps); i++ {
		if engine == "local" {
			albumResps[i].Path = path.Join(config.Config.PublicPrefix, albums[i].Uri)
		} else {
			// TODO: 其他engine
		}
		albumResps[i].Uri = util.UrlUtil.ToAbsoluteUrl(albums[i].Uri)
		albumResps[i].Size = util.ServerUtil.GetFmtSize(uint64(albums[i].Size))
	}
	return response.PageResp{
		PageNo:   page.PageNo,
		PageSize: page.PageSize,
		Count:    count,
		Lists:    albumResps,
	}, nil
}

// AlbumRename 相册文件重命名
func (albSrv albumService) AlbumRename(c *gin.Context, id uint, name string) (e error) {
	var album common.CommonAlbum
	err := albSrv.db.Where("id = ? AND is_delete = ?", id, 0).Limit(1).First(&album).Error
	if e = response.CheckErrDBNotRecord(err, "文件丢失！"); e != nil {
		return
	}
	if e = response.CheckErr(err, "AlbumRename First err"); e != nil {
		return
	}
	album.Name = name
	album.UpdateUserCode = config.UserConfig.GetUserCode(c)
	err = albSrv.db.Updates(&album).Error
	e = response.CheckErr(err, "AlbumRename Save err")
	return
}

// AlbumMove 相册文件移动
func (albSrv albumService) AlbumMove(c *gin.Context, ids []uint, cid int) (e error) {
	var albums []common.CommonAlbum
	err := albSrv.db.Where("id in ? AND is_delete = ?", ids, 0).Find(&albums).Error
	if e = response.CheckErr(err, "AlbumMove Find err"); e != nil {
		return
	}
	if len(albums) == 0 {
		return response.AssertArgumentError.Make("文件丢失！")
	}
	if cid > 0 {
		err = albSrv.db.Where("id = ? AND is_delete = ?", cid, 0).Limit(1).First(&common.CommonAlbumCate{}).Error
		if e = response.CheckErrDBNotRecord(err, "类目已不存在！"); e != nil {
			return
		}
		if e = response.CheckErr(err, "AlbumMove First err"); e != nil {
			return
		}
	}
	// 优化后：使用 UpdateColumns + Map
	err = albSrv.db.Model(&common.CommonAlbum{}).Where("id in ?", ids).
		UpdateColumns(map[string]interface{}{
			"cid":            cid,
			"UpdateUserCode": config.UserConfig.GetUserCode(c),
			"UpdateTime":     time.Now(),
		}).Error
	e = response.CheckErr(err, "AlbumMove UpdateColumn err")
	return
}

// AlbumAdd 相册文件新增
func (albSrv albumService) AlbumAdd(c *gin.Context, addReq req.CommonAlbumAddReq) (res uint, e error) {
	var alb common.CommonAlbum
	//var params map[string]interface{}
	//if err := mapstructure.Decode(params, &alb); err != nil {
	//	core.Logger.Errorf("AlbumAdd Decode err: err=[%+v]", err)
	//	return response.SystemError
	//}
	response.Copy(&alb, addReq)
	adminCode := config.UserConfig.GetUserCode(c)
	alb.CreateUserCode = adminCode
	alb.UpdateUserCode = adminCode
	alb.Code = util.GetInstance().Generate32BitStringCode()
	err := albSrv.db.Create(&alb).Error
	if e = response.CheckErr(err, "AlbumAdd Create err"); e != nil {
		return
	}
	return alb.ID, nil
}

// AlbumDel 相册文件删除
func (albSrv albumService) AlbumDel(c *gin.Context, ids []uint) (e error) {
	var albums []common.CommonAlbum
	err := albSrv.db.Where("id in ? AND is_delete = ?", ids, 0).Find(&albums).Error
	if e = response.CheckErr(err, "AlbumDel Find err"); e != nil {
		return
	}
	if len(albums) == 0 {
		return response.AssertArgumentError.Make("文件丢失！")
	}
	err = albSrv.db.Model(&common.CommonAlbum{}).Where("id in ?", ids).Updates(
		common.CommonAlbum{IsDelete: 1, DeleteTime: time.Now(), UpdateUserCode: config.UserConfig.GetUserCode(c)}).Error
	e = response.CheckErr(err, "AlbumDel UpdateColumn err")
	return
}

// CateList 相册分类列表
func (albSrv albumService) CateList(c *gin.Context, listReq req.CommonCateListReq) (mapList []interface{}, e error) {
	var cates []common.CommonAlbumCate
	cateModel := albSrv.db.Where("is_delete = ?", 0).Order("id desc")
	if listReq.Type > 0 {
		cateModel = cateModel.Where("type = ?", listReq.Type)
	}
	if listReq.Name != "" {
		cateModel = cateModel.Where("name like ?", "%"+listReq.Name+"%")
	}
	err := cateModel.Find(&cates).Error
	if e = response.CheckErr(err, "CateList Find err"); e != nil {
		return
	}
	cateResps := []resp.CommonCateListResp{}
	response.Copy(&cateResps, cates)
	return util.ArrayUtil.ListToTree(
		util.ConvertUtil.StructsToMaps(cateResps), "id", "pid", "children"), nil
}

// CateAdd 分类新增
func (albSrv albumService) CateAdd(c *gin.Context, addReq req.CommonCateAddReq) (e error) {
	var cate common.CommonAlbumCate
	response.Copy(&cate, addReq)
	adminCode := config.UserConfig.GetUserCode(c)
	cate.CreateUserCode = adminCode
	cate.UpdateUserCode = adminCode
	cate.Code = util.GetInstance().Generate32BitStringCode()
	err := albSrv.db.Create(&cate).Error
	e = response.CheckErr(err, "CateAdd Create err")
	return
}

// CateRename 分类重命名
func (albSrv albumService) CateRename(c *gin.Context, id uint, name string) (e error) {
	var cate common.CommonAlbumCate
	err := albSrv.db.Where("id = ? AND is_delete = ?", id, 0).Limit(1).First(&cate).Error
	if e = response.CheckErrDBNotRecord(err, "分类已不存在！"); e != nil {
		return
	}
	if e = response.CheckErr(err, "CateRename First err"); e != nil {
		return
	}
	cate.Name = name
	cate.UpdateUserCode = config.UserConfig.GetUserCode(c)
	err = albSrv.db.Updates(&cate).Error
	e = response.CheckErr(err, "CateRename Save err")
	return
}

// CateDel 分类删除
func (albSrv albumService) CateDel(c *gin.Context, id uint) (e error) {
	var cate common.CommonAlbumCate
	err := albSrv.db.Where("id = ? AND is_delete = ?", id, 0).Limit(1).First(&cate).Error
	if e = response.CheckErrDBNotRecord(err, "分类已不存在！"); e != nil {
		return
	}
	if e = response.CheckErr(err, "CateDel First err"); e != nil {
		return
	}
	r := albSrv.db.Where("cid = ? AND is_delete = ?", id, 0).Limit(1).Find(&common.CommonAlbum{})
	if e = response.CheckErr(r.Error, "CateDel Find err"); e != nil {
		return
	}
	if r.RowsAffected > 0 {
		return response.AssertArgumentError.Make("当前分类正被使用中,不能删除！")
	}
	cate.IsDelete = 1
	cate.DeleteTime = time.Now()
	cate.UpdateUserCode = config.UserConfig.GetUserCode(c)
	err = albSrv.db.Save(&cate).Error
	e = response.CheckErr(err, "CateDel Save err")
	return
}
