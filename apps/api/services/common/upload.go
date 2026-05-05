package common

import (
	"github.com/gin-gonic/gin"
	"inuang/apps/api/schemas/req"
	"inuang/apps/api/schemas/resp"
	"inuang/core/response"
	"inuang/plugin"
	"mime/multipart"
)

type IUploadService interface {
	UploadImage(c *gin.Context, file *multipart.FileHeader, cid uint, aid uint) (res resp.CommonUploadFileResp, e error)
	UploadVideo(c *gin.Context, file *multipart.FileHeader, cid uint, aid uint) (res resp.CommonUploadFileResp, e error)
}

// NewUploadService 初始化
func NewUploadService(albSrv IAlbumService) IUploadService {
	return &uploadService{albSrv}
}

// uploadService 上传服务实现类
type uploadService struct {
	albSrv IAlbumService
}

// UploadImage 上传图片
func (upSrv uploadService) UploadImage(c *gin.Context, file *multipart.FileHeader, cid uint, aid uint) (res resp.CommonUploadFileResp, e error) {
	return upSrv.uploadFile(c, file, "image", 10, cid, aid)
}

// UploadVideo 上传视频
func (upSrv uploadService) UploadVideo(c *gin.Context, file *multipart.FileHeader, cid uint, aid uint) (res resp.CommonUploadFileResp, e error) {
	return upSrv.uploadFile(c, file, "video", 20, cid, aid)
}

// uploadFile 上传文件
func (upSrv uploadService) uploadFile(c *gin.Context, file *multipart.FileHeader, folder string, fileType int, cid uint, aid uint) (res resp.CommonUploadFileResp, e error) {
	var upRes *plugin.UploadFile
	if upRes, e = plugin.StorageDriver.Upload(file, folder, fileType); e != nil {
		return
	}
	var addReq req.CommonAlbumAddReq
	response.Copy(&addReq, upRes)
	addReq.Aid = aid
	addReq.Cid = cid
	var albumId uint
	if albumId, e = upSrv.albSrv.AlbumAdd(c, addReq); e != nil {
		return
	}
	response.Copy(&res, addReq)
	res.ID = albumId
	res.Path = upRes.Path
	return res, nil
}
