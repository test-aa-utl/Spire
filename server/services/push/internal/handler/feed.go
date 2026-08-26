package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/test-aa-utl/Spire/common/pkg/logger"
	"github.com/test-aa-utl/Spire/common/utils"
	"github.com/test-aa-utl/Spire/services/push/internal/service"
)

// FeedHandler 视频推送
type FeedHandler struct {
	feedService *service.FeedService
}

func NewFeedHandler() *FeedHandler {
	return &FeedHandler{
		feedService: service.NewFeedService(),
	}
}

// @Summary 热门数据推送
// @Description 热门数据推送（默认一次查询10条返回）
// @Tags 视频推送
// @Success 200 {object} utils.Response{}
// @Router /feed/hot [post]
func (h *FeedHandler) Hot(c *gin.Context) {
	list, err := h.feedService.GetHotList(10)
	if err != nil {
		logger.Error("获取热门视频失败", "error", err)
		utils.Error(c, utils.ErrorCode, err.Error())
		return
	}

	utils.Success(c, gin.H{
		"list": list,
	})
}
