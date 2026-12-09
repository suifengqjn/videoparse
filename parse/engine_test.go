package parse

import "testing"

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
