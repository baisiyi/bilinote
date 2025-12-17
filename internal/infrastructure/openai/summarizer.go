package openai

import (
	"context"
	"fmt"
	"strings"

	"github.com/baisiyi/bilinote/internal/domain"
	"github.com/sashabaranov/go-openai"
)

type OpenAISummarizer struct {
	client *openai.Client
	model  string
}

func NewOpenAISummarizer(apiKey, baseUrl, model string) *OpenAISummarizer {
	config := openai.DefaultConfig(apiKey)
	if baseUrl != "" {
		config.BaseURL = baseUrl
	}
	return &OpenAISummarizer{
		client: openai.NewClientWithConfig(config),
		model:  model,
	}
}

func (s *OpenAISummarizer) Summarize(video *domain.Video) (*domain.Note, error) {
	// 简单截断 (MVP)
	text := video.Subtitles
	if len(text) > 15000 {
		text = text[:15000] + "..."
	}

	resp, err := s.client.CreateChatCompletion(
		context.Background(),
		openai.ChatCompletionRequest{
			Model: s.model,
			Messages: []openai.ChatCompletionMessage{
				{Role: openai.ChatMessageRoleSystem, Content: domain.NotePrompt},
				{Role: openai.ChatMessageRoleUser, Content: fmt.Sprintf("标题：%s\n内容：%s", video.Title, text)},
			},
		},
	)

	if err != nil {
		return nil, err
	}

	content := resp.Choices[0].Message.Content
	// 如果由于截断导致不完整，加上提示
	if strings.HasSuffix(text, "...") {
		content += "\n\n> *(注：由于 Token 限制，仅基于视频前部内容生成)*"
	}

	return &domain.Note{
		Title:   video.Title,
		Content: content,
	}, nil
}
