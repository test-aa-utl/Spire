package dtos

// UploadVideoResponse 视频上传成功后返回的响应体。
//
// 字段说明：
//
//	ID          — 视频自增 ID
//	UserID      — 上传者用户 ID
//	TagName     — 关联的标签名（从 tags 表查询得到）
//	Title       — 视频标题
//	Description — 视频描述
//	FileName    — 原始上传文件名
//	FilePath    — 服务端相对存储路径
//	FileSize    — 文件大小（字节）
//	MimeType    — MIME 类型
//	Duration    — 视频时长（秒），当前为 0
//	Width       — 视频宽度（像素），当前为 0
//	Height      — 视频高度（像素），当前为 0
//	Status      — 视频状态（0:处理中 1:就绪 2:失败）
//	CreatedAt   — 入库时间（格式化字符串）
//	UpdatedAt   — 更新时间（格式化字符串）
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

// VideoListItem 视频列表项，用于 Feed 热门推荐、搜索列表等接口。
//
// FileURL 已拼接完整的可访问链接（基于 BASE_URL + /uploads/ + 相对路径），
// 前端可直接使用，无需再拼接。
//
// 字段说明：
//
//	ID          — 视频自增 ID
//	Title       — 视频标题
//	Description — 视频描述
//	FileURL     — 视频文件完整访问地址（可直接播放/下载）
//	FileName    — 原始上传文件名
//	FileSize    — 文件大小（字节）
//	MimeType    — MIME 类型
//	Duration    — 视频时长（秒）
//	Width       — 视频宽度（像素）
//	Height      — 视频高度（像素）
//	TagName     — 关联的标签名
//	CreatedAt   — 入库时间（格式化字符串）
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
