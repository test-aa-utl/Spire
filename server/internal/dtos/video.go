package dtos

// 上传视频响应
type UploadVideoResponse struct {
	ID          uint    `json:"id"`
	UserID      uint    `json:"user_id"`
	TagName     string  `json:"tag_name"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	FileName    string  `json:"file_name"`
	FilePath    string  `json:"file_path"`
	FileSize    int64   `json:"file_size"`
	MimeType    string  `json:"mime_type"`
	Duration    float64 `json:"duration"`
	Width       int     `json:"width"`
	Height      int     `json:"height"`
	Status      int     `json:"status"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

// 视频列表项（用于 Feed / 列表接口）
type VideoListItem struct {
	ID          uint    `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	FileURL     string  `json:"file_url"`
	FileName    string  `json:"file_name"`
	FileSize    int64   `json:"file_size"`
	MimeType    string  `json:"mime_type"`
	Duration    float64 `json:"duration"`
	Width       int     `json:"width"`
	Height      int     `json:"height"`
	TagName     string  `json:"tag_name"`
	CreatedAt   string  `json:"created_at"`
}
