package common

import (
	"inuang/middleware"
	"github.com/gin-gonic/gin"
	"inuang/apps/api/schemas/req"
	"inuang/apps/api/services/common"
	"inuang/config"
	"inuang/core"
	"inuang/core/response"
	"inuang/util"
)

var UploadGroup = core.Group("/common", newUploadHandler, regUpload)

func newUploadHandler(srv common.IUploadService) *uploadHandler {
	return &uploadHandler{srv: srv}
}

func regUpload(rg *gin.RouterGroup, group *core.GroupBase) error {
	return group.Reg(func(handle *uploadHandler) {
		rg.POST("/upload/image", middleware.RecordLog("上传图片", middleware.RequestFile), handle.uploadImage)
		rg.POST("/upload/video", middleware.RecordLog("上传视频", middleware.RequestFile), handle.uploadVideo)
	})
}

type uploadHandler struct {
	srv common.IUploadService
}

// uploadImage 上传图片
func (uh uploadHandler) uploadImage(c *gin.Context) {
	var uReq req.CommonUploadImageReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyBody(c, &uReq)) {
		return
	}
	file, ve := util.VerifyUtil.VerifyFile(c, "file")
	if response.IsFailWithResp(c, ve) {
		return
	}
	res, err := uh.srv.UploadImage(c, file, uReq.Cid, config.UserConfig.GetUserId(c))
	response.CheckAndRespWithData(c, res, err)
}

// uploadVideo 上传视频
func (uh uploadHandler) uploadVideo(c *gin.Context) {
	var uReq req.CommonUploadImageReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyBody(c, &uReq)) {
		return
	}
	file, ve := util.VerifyUtil.VerifyFile(c, "file")
	if response.IsFailWithResp(c, ve) {
		return
	}
	res, err := uh.srv.UploadVideo(c, file, uReq.Cid, config.UserConfig.GetUserId(c))
	response.CheckAndRespWithData(c, res, err)
}
