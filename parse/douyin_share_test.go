package parse

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestDouyinMobileSharePage(t *testing.T) {
	const id = "7719704485072798053"
	client := &http.Client{Transport: testTransport(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodGet || req.Header.Get("User-Agent") != douyinShareUA {
			t.Fatalf("unexpected request: %s %s", req.Method, req.URL)
		}
		switch req.URL.Host {
		case "v.douyin.com":
			return &http.Response{StatusCode: 302, Header: http.Header{"Location": {"https://www.iesdouyin.com/share/video/" + id + "/"}}, Body: http.NoBody, Request: req}, nil
		case "www.iesdouyin.com":
			body := `<script>window._ROUTER_DATA = {"loaderData":{"video":{"videoInfoRes":{"item_list":[{"aweme_id":` + id + `,"desc":"title with }","video":{"play_addr":{"url_list":["https://aweme.snssdk.com/aweme/v1/playwm/?video_id=demo&ratio=720p"]}}}]}}}};</script>`
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
		default:
			t.Fatalf("unexpected fallback request: %s", req.URL)
			return nil, nil
		}
	})}
	result := Parse(context.Background(), "https://v.douyin.com/example/", Options{Client: client})
	if result.Code != 200 || result.Data.VideoID != id || result.Data.URL == nil || result.Data.Title != "title with }" {
		t.Fatalf("unexpected result: %#v", result)
	}
	const want = "https://www.iesdouyin.com/aweme/v1/play/?line=0&ratio=720p&video_id=demo"
	if *result.Data.URL != want {
		t.Fatalf("playback URL = %q, want %q", *result.Data.URL, want)
	}
}
