package bilibili

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/baisiyi/bilinote/internal/domain"
	"github.com/baisiyi/bilinote/pkg/wbi"

	"github.com/go-resty/resty/v2"
	"github.com/tidwall/gjson"
)

const (
	APIView      = "https://api.bilibili.com/x/web-interface/view"
	APIPlayerWbi = "https://api.bilibili.com/x/player/wbi/v2"
)

// BiliFetcher 结构体
type BiliFetcher struct {
	client *resty.Client
}

// NewBiliFetcher 工厂函数
func NewBiliFetcher() *BiliFetcher {
	client := resty.New().
		SetHeader("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36").
		SetHeader("Referer", "https://www.bilibili.com")

	if sess := os.Getenv("BILIBILI_SESSDATA"); sess != "" {
		client.SetHeader("Cookie", "SESSDATA="+sess)
	}

	return &BiliFetcher{client: client}
}

// Fetch 实现了 domain.Fetcher 接口
func (f *BiliFetcher) Fetch(bvID string) (*domain.Video, error) {
	// Step 1: 获取元数据
	resp, err := f.client.R().SetQueryParam("bvid", bvID).Get(APIView)
	if err != nil {
		return nil, fmt.Errorf("request view api failed: %w", err)
	}

	aid := gjson.GetBytes(resp.Body(), "data.aid").String()
	cid := gjson.GetBytes(resp.Body(), "data.cid").String()
	title := gjson.GetBytes(resp.Body(), "data.title").String()

	if aid == "" || cid == "" {
		return nil, fmt.Errorf("invalid video metadata (check bvID or cookie)")
	}

	// Step 2: 获取字幕 URL (Wbi)
	params := map[string]string{"bvid": bvID, "aid": aid, "cid": cid}
	signedQuery, err := wbi.SignWbi(params)
	if err != nil {
		return nil, fmt.Errorf("wbi signing failed: %w", err)
	}

	respPlayer, err := f.client.R().Get(APIPlayerWbi + "?" + signedQuery)
	if err != nil {
		return nil, fmt.Errorf("request player api failed: %w", err)
	}

	// 解析字幕 URL (复用之前的逻辑)
	subList := gjson.GetBytes(respPlayer.Body(), "data.subtitle.subtitles").Array()
	var subUrl string
	for _, sub := range subList {
		if strings.Contains(sub.Get("lan").String(), "zh") {
			subUrl = sub.Get("subtitle_url").String()
			if subUrl == "" {
				subUrl = sub.Get("url").String()
			}
			if subUrl != "" {
				break
			}
		}
	}
	if subUrl == "" && len(subList) > 0 {
		subUrl = subList[0].Get("url").String() // 兜底
	}

	if subUrl == "" {
		return nil, fmt.Errorf("no subtitle found")
	}

	if !strings.HasPrefix(subUrl, "http") {
		subUrl = "https:" + subUrl
	}

	// Step 3: 下载内容
	respSub, err := f.client.R().Get(subUrl)
	if err != nil || respSub.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("download subtitle failed")
	}

	var sb strings.Builder
	gjson.GetBytes(respSub.Body(), "body.#.content").ForEach(func(_, value gjson.Result) bool {
		sb.WriteString(value.String() + " ")
		return true
	})

	return &domain.Video{
		ID:        bvID,
		Title:     title,
		Subtitles: sb.String(),
	}, nil
}
