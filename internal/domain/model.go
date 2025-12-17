package domain

// Video 是“视频”标准格式
type Video struct {
	ID        string // 原始 ID (如 BV号)
	Title     string // 视频标题
	Subtitles string // 纯文本字幕内容
}

// Note 是最终产出的笔记
type Note struct {
	Title   string
	Content string // Markdown 格式的内容
}

// Fetcher 定义了“获取视频数据”的能力
type Fetcher interface {
	Fetch(id string) (*Video, error)
}

// Summarizer 定义了“总结内容”的能力
type Summarizer interface {
	Summarize(video *Video) (*Note, error)
}
