package wbi

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/tidwall/gjson"
)

// Wbi 签名相关常量
const mixinKeyEncTab = "yLcBfgo0dOvRns91u3i7aApM2/h8k65jwz4_ESGqDlxetXmTPQVIWHUKZrnJ"

var (
	mixinKey   string
	imgKey     string
	subKey     string
	lastUpdate time.Time
	mu         sync.Mutex
)

// GetWbiKeys 获取最新的 img_key 和 sub_key (有缓存机制)
func GetWbiKeys() (string, string, error) {
	mu.Lock()
	defer mu.Unlock()

	// 缓存 10 分钟
	if mixinKey != "" && time.Since(lastUpdate) < 10*time.Minute {
		return imgKey, subKey, nil
	}

	resp, err := http.Get("https://api.bilibili.com/x/web-interface/nav")
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	imgURL := gjson.GetBytes(body, "data.wbi_img.img_url").String()
	subURL := gjson.GetBytes(body, "data.wbi_img.sub_url").String()

	imgKey = strings.TrimSuffix(strings.Split(imgURL, "/")[len(strings.Split(imgURL, "/"))-1], ".png")
	subKey = strings.TrimSuffix(strings.Split(subURL, "/")[len(strings.Split(subURL, "/"))-1], ".png")

	// 预计算 Mixin Key
	mixinKey = getMixinKey(imgKey + subKey)
	lastUpdate = time.Now()

	return imgKey, subKey, nil
}

// SignWbi 对参数进行签名
func SignWbi(params map[string]string) (string, error) {
	// 1. 获取 Keys
	_, _, err := GetWbiKeys()
	if err != nil {
		return "", err
	}

	// 2. 添加当前时间戳 wts
	params["wts"] = fmt.Sprintf("%d", time.Now().Unix())

	// 3. 按照 Key 排序
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// 4. 拼接参数字符串
	var queryStrBuilder strings.Builder
	for i, k := range keys {
		v := params[k]
		// 过滤特殊字符
		v = strings.ReplaceAll(v, "!", "")
		v = strings.ReplaceAll(v, "'", "")
		v = strings.ReplaceAll(v, "(", "")
		v = strings.ReplaceAll(v, ")", "")
		v = strings.ReplaceAll(v, "*", "")

		if i > 0 {
			queryStrBuilder.WriteString("&")
		}
		queryStrBuilder.WriteString(k + "=" + v)
	}
	queryStr := queryStrBuilder.String()

	// 5. 计算 MD5
	hash := md5.Sum([]byte(queryStr + mixinKey))
	w_rid := hex.EncodeToString(hash[:])

	return queryStr + "&w_rid=" + w_rid, nil
}

func getMixinKey(orig string) string {
	var table [64]int
	for i, c := range mixinKeyEncTab {
		if c != '-' { // padding
			table[i] = int(c)
		}
	}
	// 上面的 table 初始化逻辑是错的，直接用硬编码映射表更安全
	// 修正 MixinKey 生成逻辑:
	// 对应表:
	// [46, 47, 18, 2, 53, 8, 23, 32, 15, 50, 10, 31, 58, 3, 45, 35, 27, 43, 5, 49, 33, 9, 42, 19, 29, 28, 14, 39, 12, 38, 41, 13, 37, 48, 7, 16, 24, 55, 40, 61, 26, 17, 0, 1, 60, 51, 30, 4, 22, 25, 54, 21, 56, 59, 6, 63, 57, 62, 11, 36, 20, 34, 44, 52]
	mapIndices := []int{
		46, 47, 18, 2, 53, 8, 23, 32, 15, 50, 10, 31, 58, 3, 45, 35, 27, 43, 5, 49,
		33, 9, 42, 19, 29, 28, 14, 39, 12, 38, 41, 13, 37, 48, 7, 16, 24, 55, 40,
		61, 26, 17, 0, 1, 60, 51, 30, 4, 22, 25, 54, 21, 56, 59, 6, 63, 57, 62, 11,
		36, 20, 34, 44, 52,
	}

	var strBuilder strings.Builder
	for _, idx := range mapIndices {
		if idx < len(orig) {
			strBuilder.WriteByte(orig[idx])
		}
	}
	return strBuilder.String()[:32]
}
