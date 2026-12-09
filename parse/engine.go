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

// ParseURL extracts a supported link from a URL or copied share text and parses it.
func ParseURL(input string) Response {
	return Parse(context.Background(), input, Options{})
}

func Detect(input string, o Options) (Parser, error) {
	_, parser, err := selectLink(input, o)
	return parser, err
}

func Parse(ctx context.Context, input string, o Options) Response {
	link, parser, err := selectLink(input, o)
	if err != nil {
		return fail(400, err)
	}
	return parser.Parse(ctx, link)
}

func selectLink(input string, o Options) (string, Parser, error) {
	input = html.UnescapeString(input)
	input = strings.NewReplacer("\u00a0", " ", `\:`, ":", `\/`, "/").Replace(input)
	for _, candidate := range shareLinkPattern.FindAllString(input, -1) {
		candidate = strings.TrimRightFunc(candidate, func(r rune) bool {
			return unicode.IsSpace(r) || strings.ContainsRune(".,;!)]}", r)
		})
		link, err := url.Parse(candidate)
		if err != nil || link.User != nil || link.Hostname() == "" {
			continue
		}
		link.Scheme = strings.ToLower(link.Scheme)
		if parser, err := detectHost(strings.ToLower(strings.TrimSuffix(link.Hostname(), ".")), o); err == nil {
			return link.String(), parser, nil
		}
	}
	return "", nil, ErrUnsupported
}

func detectHost(host string, o Options) (Parser, error) {
	matches := func(domain string) bool { return host == domain || strings.HasSuffix(host, "."+domain) }
	switch {
	case matches("douyin.com"):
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
