package store

import (
	"encoding/json"
	"testing"
)

// 官方库里 __background_image__ 是裸 data URL;main 自己写的是 {"image": ...}。两种都要读得出。
func TestNormalizeBackground(t *testing.T) {
	const img = "data:image/png;base64,AAAA"
	quoted, _ := json.Marshal(img)
	for name, in := range map[string]string{
		"裸 data URL":     img,
		"带空白的裸 data URL": "  " + img + "\n",
		"JSON 字符串":       string(quoted),
		"main 的对象":       `{"image":"` + img + `"}`,
	} {
		var f struct {
			Image string `json:"image"`
		}
		if err := json.Unmarshal([]byte(normalizeBackground(in)), &f); err != nil || f.Image != img {
			t.Errorf("%s: 得到 %q, %v", name, f.Image, err)
		}
	}
}
