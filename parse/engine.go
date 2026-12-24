package parse

import (
	"context"
	"errors"
	"html"
	"net/url"
	"regexp"
	"strings"
	"unicode"
)

var ErrUnsupported = errors.New("暂不支持该链接")

var shareLinkPattern = regexp.MustCompile(`(?i)https?://[^\s"'<>，。；！？、）》】]+`)

// ParseURL extracts a link from a URL or copied share text and parses it.
func ParseURL(input string) Response {
	return Parse(context.Background(), input, Options{})
}

func Detect(input string, o Options) (Parser, error) {
	_, parser, err := selectLink(input, o)
	return parser, err
}

// ExtractShareURL returns the URL selected from copied share text.
func ExtractShareURL(input string) string {
	link, _, _ := selectLink(input, Options{})
	return link
}

func Parse(ctx context.Context, input string, o Options) Response {
	link, parser, err := selectLink(input, o)
	if link == "" {
		return fail(400, "没有找到有效的 HTTP 或 HTTPS 链接")
	}
	if err == nil {
		result := parser.Parse(ctx, link)
		if _, isNetease := parser.(*Netease); isNetease {
			return result
		}
		if result.Code == 200 && hasMedia(result.Data) {
			return result
		}
	}
	if ctx.Err() != nil {
		return fail(504, "解析已取消或超时")
	}
	return parseFallback(ctx, link, o)
}

func selectLink(input string, o Options) (string, Parser, error) {
	input = html.UnescapeString(input)
	input = strings.NewReplacer("\u00a0", " ", `\:`, ":", `\/`, "/").Replace(input)
	var firstLink string
	for _, candidate := range shareLinkPattern.FindAllString(input, -1) {
		candidate = strings.TrimRightFunc(candidate, func(r rune) bool {
			return unicode.IsSpace(r) || strings.ContainsRune(".,;!)]}", r)
		})
		link, err := url.Parse(candidate)
		if err != nil || link.User != nil || link.Hostname() == "" {
			continue
		}
		link.Scheme = strings.ToLower(link.Scheme)
		if firstLink == "" {
			firstLink = link.String()
		}
		host := strings.ToLower(strings.TrimSuffix(link.Hostname(), "."))
		if host == "weixin.qq.com" && strings.HasPrefix(link.Path, "/sph/") {
			return link.String(), NewWxsph(o), nil
		}
		if parser, err := detectHost(host, o); err == nil {
			return link.String(), parser, nil
		}
	}
	return firstLink, nil, ErrUnsupported
}

func detectHost(host string, o Options) (Parser, error) {
	matches := func(domain string) bool { return host == domain || strings.HasSuffix(host, "."+domain) }
	switch {
	case host == "qishui.douyin.com" || host == "music.douyin.com":
		return cloudLinkParser{baseParser: newBase(o), route: "qishui"}, nil
	case matches("dola.com"):
		return cloudLinkParser{baseParser: newBase(o), route: "dola"}, nil
	case matches("channels.weixin.qq.com"):
		return NewWxsph(o), nil
	case matches("douyin.com") || matches("iesdouyin.com"):
		return NewDouyin(o), nil
	case matches("kuaishou.com") || matches("gifshow.com"):
		return NewKuaishou(o), nil
	case matches("xiaohongshu.com") || matches("xhslink.com"):
		return NewXiaohongshu(o), nil
	case matches("bilibili.com") || matches("b23.tv"):
		return NewBilibili(o), nil
	case matches("weibo.com") || matches("weibo.cn"):
		return NewWeibo(o), nil
	case matches("toutiao.com"):
		return NewToutiao(o), nil
	case matches("pipigx.com") || matches("ippzone.com"):
		return NewPipigx(o), nil
	case matches("pipix.com"):
		return NewPipixia(o), nil
	case matches("xiaochuankeji.cn") || matches("izuiyou.com"):
		return NewZuiyou(o), nil
	case matches("doubao.com"):
		return NewDoubao(o), nil
	case matches("jianying.com"):
		return NewJimeng(o), nil
	case matches("music.163.com") || matches("163cn.tv"):
		return NewNetease(o), nil
	}
	return nil, ErrUnsupported
}
