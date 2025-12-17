package main

import (
	"github.com/baisiyi/bilinote/internal/domain"
	"github.com/briandowns/spinner"
)

type LoadingFetcher struct {
	realFetcher domain.Fetcher
	spinner     *spinner.Spinner
}

func NewLoadingFetcher(realFetcher domain.Fetcher, s *spinner.Spinner) *LoadingFetcher {
	return &LoadingFetcher{
		realFetcher: realFetcher,
		spinner:     s,
	}
}

func (l *LoadingFetcher) Fetch(bvID string) (*domain.Video, error) {
	// 1. 更新动画文案
	l.spinner.Suffix = " 正在潜入 Bilibili 获取元数据..."
	// 确保颜色是醒目的
	_ = l.spinner.Color("green")

	// 2. 调用原始逻辑
	video, err := l.realFetcher.Fetch(bvID)

	return video, err
}

type LoadingSummarizer struct {
	realSummarizer domain.Summarizer
	spinner        *spinner.Spinner
}

func NewLoadingSummarizer(realSummarizer domain.Summarizer, s *spinner.Spinner) *LoadingSummarizer {
	return &LoadingSummarizer{
		realSummarizer: realSummarizer,
		spinner:        s,
	}
}

func (l *LoadingSummarizer) Summarize(video *domain.Video) (*domain.Note, error) {
	// 1. 更新动画文案
	l.spinner.Suffix = " AI 大脑正在高速运转 (这可能需要 20 秒)..."
	_ = l.spinner.Color("magenta") // 换个颜色代表 AI 阶段

	// 2. 调用原始逻辑
	note, err := l.realSummarizer.Summarize(video)

	return note, err
}
