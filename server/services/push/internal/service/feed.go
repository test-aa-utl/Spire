package service

import (
	"fmt"
	"strings"

	configs "github.com/test-aa-utl/Spire/common/configs"
	"github.com/test-aa-utl/Spire/common/dtos"
	"github.com/test-aa-utl/Spire/services/push/internal/repository"
)

type FeedService struct {
	videoRepo *repository.VideoRepository
	tagsRepo  *repository.TagsRepository
}

func NewFeedService() *FeedService {
	return &FeedService{
		videoRepo: repository.NewVideoRepository(),
		tagsRepo:  repository.NewTagsRepository(),
	}
}

// GetHotList 获取热门视频列表
func (s *FeedService) GetHotList(limit int) ([]dtos.VideoListItem, error) {
	if limit <= 0 {
		limit = 10
	}

	videos, err := s.videoRepo.FindHot(limit)
	if err != nil {
		return nil, fmt.Errorf("获取热门视频失败")
	}

	// 收集所有 tag_id，批量查询标签
	tagIDs := make(map[uint]string)
	for _, v := range videos {
		if v.TagID > 0 {
			tagIDs[v.TagID] = ""
		}
	}

	// 批量填充标签名
	if len(tagIDs) > 0 {
		tags, err := s.tagsRepo.FindAllEnabled()
		if err == nil {
			for _, t := range tags {
				if _, ok := tagIDs[t.ID]; ok {
					tagIDs[t.ID] = t.TagName
				}
			}
		}
	}

	list := make([]dtos.VideoListItem, 0, len(videos))
	baseURL := strings.TrimRight(configs.AppConfig.Server.BaseURL, "/")

	for _, v := range videos {
		tagName := tagIDs[v.TagID]
		item := dtos.VideoListItem{
			ID:          v.ID,
			Title:       v.Title,
			Description: v.Description,
			FileURL:     fmt.Sprintf("%s/uploads/%s", baseURL, v.FilePath),
			FileName:    v.FileName,
			FileSize:    v.FileSize,
			MimeType:    v.MimeType,
			Duration:    v.Duration,
			Width:       v.Width,
			Height:      v.Height,
			TagName:     tagName,
			CreatedAt:   v.CreatedAt.Format("2006-01-02 15:04:05"),
		}
		list = append(list, item)
	}

	return list, nil
}
