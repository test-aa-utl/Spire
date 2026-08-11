package service

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	config "github.com/test-aa-utl/Spire/internal/configs"
	dto "github.com/test-aa-utl/Spire/internal/dtos"
	model "github.com/test-aa-utl/Spire/internal/models"
	"github.com/test-aa-utl/Spire/internal/repository"
	"github.com/test-aa-utl/Spire/pkg/logger"

	"github.com/google/uuid"
)

// 允许的视频 MIME 类型
var allowedMimeTypes = map[string]bool{
	"video/mp4":        true,
	"video/avi":        true,
	"video/x-msvideo":  true,
	"video/mkv":        true,
	"video/x-matroska": true,
	"video/mov":        true,
	"video/quicktime":  true,
	"video/webm":       true,
}

type VideoService struct {
	videoRepo *repository.VideoRepository
	tagsRepo  *repository.TagsRepository
}

func NewVideoService() *VideoService {
	return &VideoService{
		videoRepo: repository.NewVideoRepository(),
		tagsRepo:  repository.NewTagsRepository(),
	}
}

// Upload 上传视频
func (s *VideoService) Upload(userID uint, title, description, tagName string, file *multipart.FileHeader) (*dto.UploadVideoResponse, error) {
	// 校验标签
	tag, err := s.tagsRepo.FindByTagName(tagName)
	if err != nil {
		return nil, fmt.Errorf("标签不存在: %s", tagName)
	}
	if tag.Status != 1 {
		return nil, fmt.Errorf("标签已禁用: %s", tagName)
	}

	// 校验文件类型
	mimeType := file.Header.Get("Content-Type")
	if !allowedMimeTypes[mimeType] {
		return nil, fmt.Errorf("不支持的文件类型: %s，仅支持 mp4、avi、mkv、mov、webm", mimeType)
	}

	// 校验文件大小
	maxSize := config.AppConfig.Upload.MaxSize * 1024 * 1024 // MB 转 字节
	if maxSize <= 0 {
		maxSize = 500 * 1024 * 1024 // 默认 500MB
	}
	if file.Size > maxSize {
		return nil, fmt.Errorf("文件大小 %d 超过限制 %dMB", file.Size, config.AppConfig.Upload.MaxSize)
	}

	// 生成唯一文件名
	ext := filepath.Ext(file.Filename)
	if ext == "" {
		ext = ".mp4"
	}
	uniqueName := fmt.Sprintf("%s%s", uuid.New().String(), strings.ToLower(ext))

	// 存储目录: uploads/videos/YYYY/MM/DD/
	uploadDir := config.AppConfig.Upload.Dir
	dateDir := time.Now().Format("2006/01/02")
	fullDir := filepath.Join(uploadDir, "videos", dateDir)
	if err := os.MkdirAll(fullDir, 0755); err != nil {
		logger.Error("创建上传目录失败", "dir", fullDir, "error", err)
		return nil, fmt.Errorf("创建上传目录失败")
	}

	// 保存文件
	relativePath := filepath.Join("videos", dateDir, uniqueName)
	fullPath := filepath.Join(uploadDir, relativePath)

	src, err := file.Open()
	if err != nil {
		logger.Error("打开上传文件失败", "file", file.Filename, "error", err)
		return nil, fmt.Errorf("打开上传文件失败")
	}
	defer src.Close()

	dst, err := os.Create(fullPath)
	if err != nil {
		logger.Error("创建目标文件失败", "path", fullPath, "error", err)
		return nil, fmt.Errorf("创建目标文件失败")
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		logger.Error("写入文件失败", "path", fullPath, "error", err)
		return nil, fmt.Errorf("写入文件失败")
	}

	// 如果 title 为空，使用文件名（去掉扩展名）
	if title == "" {
		title = strings.TrimSuffix(file.Filename, ext)
	}

	// 入库
	video := &model.Video{
		UserID:      userID,
		TagID:       tag.ID,
		Title:       title,
		Description: description,
		FileName:    file.Filename,
		FilePath:    relativePath,
		FileSize:    file.Size,
		MimeType:    mimeType,
		Status:      0, // 处理中
	}

	if err := s.videoRepo.Create(video); err != nil {
		logger.Error("视频信息入库失败", "error", err)
		// 入库失败则删除已保存的文件
		os.Remove(fullPath)
		return nil, fmt.Errorf("视频信息入库失败")
	}

	logger.Info("视频上传成功", "video_id", video.ID, "user_id", userID, "title", title, "tag", tag.TagName)

	return &dto.UploadVideoResponse{
		ID:          video.ID,
		UserID:      video.UserID,
		TagName:     tag.TagName,
		Title:       video.Title,
		Description: video.Description,
		FileName:    video.FileName,
		FilePath:    video.FilePath,
		FileSize:    video.FileSize,
		MimeType:    video.MimeType,
		Duration:    video.Duration,
		Width:       video.Width,
		Height:      video.Height,
		Status:      video.Status,
		CreatedAt:   video.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   video.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

// GetHotList 获取热门视频列表
func (s *VideoService) GetHotList(limit int) ([]dto.VideoListItem, error) {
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

	list := make([]dto.VideoListItem, 0, len(videos))
	baseURL := strings.TrimRight(config.AppConfig.Server.BaseURL, "/")

	for _, v := range videos {
		tagName := tagIDs[v.TagID]
		item := dto.VideoListItem{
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
