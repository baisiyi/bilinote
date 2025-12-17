package service

import (
	"fmt"

	"github.com/baisiyi/bilinote/internal/domain"
)

type NoteService struct {
	fetcher    domain.Fetcher
	summarizer domain.Summarizer
}

func NewNoteService(f domain.Fetcher, s domain.Summarizer) *NoteService {
	return &NoteService{fetcher: f, summarizer: s}
}

// GenerateNote 执行核心业务流程
func (s *NoteService) GenerateNote(id string) (*domain.Note, error) {
	// 1. 获取视频数据
	// 这里可以加日志、重试逻辑等
	video, err := s.fetcher.Fetch(id)
	if err != nil {
		return nil, fmt.Errorf("fetching video failed: %w", err)
	}

	// 2. 执行 AI 总结
	note, err := s.summarizer.Summarize(video)
	if err != nil {
		return nil, fmt.Errorf("summarizing failed: %w", err)
	}

	return note, nil
}
