package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/test-aa-utl/Spire/common/pkg/logger"
	"github.com/test-aa-utl/Spire/common/utils"
	"github.com/test-aa-utl/Spire/services/file/internal/service"
)

type VideoHandler struct {
	videoService *service.VideoService
}

func NewVideoHandler() *VideoHandler {
	return &VideoHandler{
		videoService: service.NewVideoService(),
	}
}

// @Summary 视频上传
// @Description 上传视频文件，支持格式（mp4、avi、mkv、mov、webm），最大 500MB
// @Tags 视频
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param file formData file true "视频文件"
// @Param title formData string false "视频标题"
// @Param description formData string false "视频描述"
// @Param tag formData string true "视频标签"
// @Success 200 {object} utils.Response{}
// @Router /video/upoload [post]
func (h *VideoHandler) Upoload(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		logger.Warn("上传请求缺少 user_id")
		utils.Error(c, utils.UnauthorizedCode, "unauthorized")
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		logger.Warn("获取上传文件失败", "error", err)
		utils.Error(c, utils.InvalidParamsCode, "请选择要上传的视频文件")
		return
	}

	tag := c.PostForm("tag")
	if tag == "" {
		logger.Warn("上传请求缺少标签")
		utils.Error(c, utils.InvalidParamsCode, "请选择视频标签")
		return
	}

	title := c.PostForm("title")
	description := c.PostForm("description")

	resp, err := h.videoService.Upload(userID.(uint), title, description, tag, file)
	if err != nil {
		logger.Warn("视频上传失败", "user_id", userID, "error", err)
		utils.Error(c, utils.ErrorCode, err.Error())
		return
	}

	utils.Success(c, resp)
}
