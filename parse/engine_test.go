package parse

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type testTransport func(*http.Request) (*http.Response, error)

func TestNeteaseCloudRejectsPlaybackPages(t *testing.T) {
	t.Setenv("BUGPK_API_KEY", "test-key")
	const link = "https://music.163.com/song?id=35301130&userid=1709499040"
	for _, tc := range []struct {
		contentType string
		wantCode    int
	}{{"audio/mpeg", 200}, {"text/html", 404}} {
		client := &http.Client{Transport: testTransport(func(req *http.Request) (*http.Response, error) {
			resp := &http.Response{StatusCode: 200, Body: http.NoBody, Request: req, Header: make(http.Header)}
			switch req.URL.Host {
			case "music.163.com":
				resp.Header.Set("Content-Type", "text/html")
			case "api-new.ifphp.com":
				if req.URL.Path != "/api/163_music" || req.URL.Query().Get("url") != link || req.URL.Query().Get("level") != "standard" {
					t.Fatalf("unexpected cloud request: %s", req.URL)
				}
				resp.Body = io.NopCloser(strings.NewReader(`{"status":200,"name":"Song","ar_name":"Artist","url":"https://audio.example/song.mp3"}`))
			case "audio.example":
				resp.StatusCode = 206
				resp.Header.Set("Content-Type", tc.contentType)
			default:
				t.Fatalf("unexpected request: %s", req.URL)
			}
			return resp, nil
		})}
		result := Parse(context.Background(), link, Options{Client: client})
		if result.Code != tc.wantCode {
			t.Fatalf("got %d want %d: %s", result.Code, tc.wantCode, result.Msg)
		}
		if tc.wantCode == 200 && (result.Data.Music == nil || result.Data.Author.Name != "Artist") {
			t.Fatalf("missing audio metadata: %#v", result.Data)
		}
	}
}

func TestWxsphDedicatedThenAggregate(t *testing.T) {
	t.Setenv("BUGPK_API_KEY", "test-key")
	const link = "https://weixin.qq.com/sph/demo?a=1&b=2"
	for _, body := range []string{
		`{"code":200,"data":{"video_url":"https://media.example/video.mp4"}}`,
		`{"code":404,"msg":"内容不可用"}`,
	} {
		calls := 0
		client := &http.Client{Transport: testTransport(func(req *http.Request) (*http.Response, error) {
			calls++
			if req.Method != http.MethodGet || req.URL.Host != "api-new.ifphp.com" ||
				req.Header.Get("X-API-Key") != "test-key" || req.URL.Query().Get("url") != link ||
				(calls == 1 && req.URL.Path != "/api/wxsph") || (calls == 2 && req.URL.Path != "/api/svparse") {
				t.Fatalf("unexpected request: %s %s", req.Method, req.URL)
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
		})}
		result := Parse(context.Background(), "分享 "+link+" 看看", Options{Client: client})
		wantCalls := 2
		if strings.Contains(body, "video_url") {
			wantCalls = 1
		}
		if calls != wantCalls || (result.Code == 200) != (wantCalls == 1) {
			t.Fatalf("calls = %d, result = %#v", calls, result)
		}
	}
}

func (f testTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestParseFallback(t *testing.T) {
	t.Setenv("BUGPK_API_KEY", "test-key")
	for _, link := range []string{
		"https://example.com/post?id=1&source=share",
		"https://www.douyin.com/video/1234567890123456789",
	} {
		called := false
		client := &http.Client{Transport: testTransport(func(req *http.Request) (*http.Response, error) {
			response := `{"aweme_detail":{"desc":"no media"}}`
			if req.URL.Path == "/api/dyjx" {
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"code":404}`)), Request: req}, nil
			}
			if req.URL.Host == "api-new.ifphp.com" {
				called = true
				if req.Method != http.MethodGet || req.URL.Path != "/api/svparse" ||
					req.URL.Query().Get("url") != link || req.Header.Get("Cookie") != "" || req.Header.Get("X-API-Key") != "test-key" {
					t.Fatalf("unexpected fallback request: %s %s", req.Method, req.URL)
				}
				response = `{"code":200,"msg":"ok","data":{"author":"示例作者","uid":"42","url":"https://media.example/video.mp4"}}`
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(response)), Request: req}, nil
		})}
		result := Parse(context.Background(), "分享 "+link+" 看看", Options{Client: client, Cookie: "platform=private"})
		if !called || result.Code != 200 || result.Data == nil || result.Data.Type != "video" ||
			result.Data.Author.ID != "42" || result.Data.URL == nil {
			t.Fatalf("fallback for %q: %#v", link, result)
		}
	}
}

func TestDoubaoCloudRoutes(t *testing.T) {
	t.Setenv("BUGPK_API_KEY", "test-key")
	for _, tc := range []struct{ link, endpoint, payload, kind string }{
		{"https://www.doubao.com/thread/test", "/api/doubao", `{"code":200,"images":[{"image_url":"https://media.example/a.jpg"}]}`, "image"},
		{"https://www.doubao.com/video-sharing?video_id=test", "/api/doubao", `{"code":200,"data":{"play_info":{"main":"https://media.example/v.mp4"}}}`, "video"},
	} {
		client := &http.Client{Transport: testTransport(func(req *http.Request) (*http.Response, error) {
			response := "{}"
			if req.URL.Host == "api-new.ifphp.com" {
				if req.URL.Path != tc.endpoint || req.URL.Query().Get("url") != tc.link {
					t.Fatalf("unexpected request: %s", req.URL)
				}
				response = tc.payload
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(response)), Request: req}, nil
		})}
		result := NewDoubao(Options{Client: client}).Parse(context.Background(), tc.link)
		if result.Code != 200 || result.Data == nil || result.Data.Type != tc.kind {
			t.Fatalf("unexpected result for %q: %#v", tc.link, result)
		}
	}
}

func TestSelectShareLink(t *testing.T) {
	const want = "https://v.douyin.com/mCtAS6Fx8kE/"
	for _, input := range []string{
		want,
		"4.64 复制打开抖音，看看【Z and H的作品】# 沉浸式角色扮演体验  https\\://v.douyin.com/mCtAS6Fx8kE/ :1pm Njp\\:/ D@U.lc 02/07&#x20;",
		"https://example.com/douyin.com https://douyin.com.example.com/ " + want + "！",
	} {
		got, parser, err := selectLink(input, Options{})
		if got != want || err != nil {
			t.Fatalf("selectLink(%q) = %q, %v; want %q", input, got, err, want)
		}
		if _, ok := parser.(*Douyin); !ok {
			t.Fatalf("parser = %T; want *Douyin", parser)
		}
	}
}
