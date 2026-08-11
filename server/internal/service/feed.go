package service

import (
	dto "github.com/test-aa-utl/Spire/internal/dtos"
)

type FeedService struct {
	videoService *VideoService
}

func NewFeedService() *FeedService {
	return &FeedService{
		videoService: NewVideoService(),
	}
}

// GetHotList 获取热门视频列表
func (s *FeedService) GetHotList(limit int) ([]dto.VideoListItem, error) {
	if limit <= 0 {
		limit = 10
	}
	return s.videoService.GetHotList(limit)
}
