package parse

import (
	"context"
	"reflect"
	"testing"
)

func TestDetectPlatforms(t *testing.T) {
	cases := []struct {
		url  string
		want any
	}{
		{"https://v.douyin.com/abc/", &Douyin{}}, {"https://v.kuaishou.com/abc", &Kuaishou{}},
		{"https://www.xiaohongshu.com/explore/abc", &Xiaohongshu{}}, {"https://b23.tv/abc", &Bilibili{}},
		{"https://weibo.com/tv/show/1:2", &Weibo{}}, {"https://www.toutiao.com/video/123", &Toutiao{}},
		{"https://h5.pipigx.com/post/1", &Pipigx{}}, {"https://h5.pipix.com/item/1", &Pipixia{}},
		{"https://share.xiaochuankeji.cn/post/1", &Zuiyou{}}, {"https://www.doubao.com/video-sharing", &Doubao{}},
		{"https://jimeng.jianying.com/item/1", &Jimeng{}}, {"https://music.163.com/song?id=1", &Netease{}},
	}
	for _, tc := range cases {
		p, err := Detect(tc.url, Options{})
		if err != nil {
			t.Fatalf("Detect(%q): %v", tc.url, err)
		}
		if got, want := typeName(p), typeName(tc.want); got != want {
			t.Errorf("Detect(%q) = %s, want %s", tc.url, got, want)
		}
	}
}

func TestDouyinFormatImageAndVideo(t *testing.T) {
	d := NewDouyin(Options{})
	image := d.format(map[string]any{"desc": "album", "images": []any{map[string]any{"url_list": []any{"https://img/1"}}}}, "1")
	if image.Type != "image" || len(image.Images) != 1 {
		t.Fatalf("unexpected image result: %#v", image)
	}
	video := d.format(map[string]any{"video": map[string]any{"duration": float64(1500), "play_addr": map[string]any{"url_list": []any{"https://video/1"}}}}, "2")
	if video.Type != "video" || video.URL == nil || video.Duration == nil || *video.Duration != 1.5 {
		t.Fatalf("unexpected video result: %#v", video)
	}
}

func TestUnsupported(t *testing.T) {
	r := Parse(context.Background(), "https://example.com/a", Options{})
	if r.Code != 400 {
		t.Fatalf("code = %d, want 400", r.Code)
	}
}

func typeName(v any) string { return reflect.TypeOf(v).String() }
