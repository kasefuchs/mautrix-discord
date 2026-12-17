package main

import (
	"fmt"
	"net/url"
	"strconv"

	"maunium.net/go/mautrix/id"
)

func appendMediaProxyQuery(base, name string, size int) string {
	parsed, err := url.Parse(base)
	if err != nil {
		return ""
	}
	query := parsed.Query()
	query.Set("name", name)
	query.Set("size", strconv.Itoa(size))
	query.Set("lossless", "true")
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func appendEmojiQuery(base, name string) string {
	return appendMediaProxyQuery(base, name, 48)
}

func (br *DiscordBridge) makeEmojiProxyURL(mxc id.ContentURI, name string) string {
	if br == nil || br.Config == nil || br.Config.Bridge.PublicAddress == "" || mxc.IsEmpty() {
		return ""
	}
	base := br.makeMediaProxyURLForPrefix(mxc, mediaProxyPrefixEmojis)
	if base == "" {
		return ""
	}
	return appendEmojiQuery(base, name)
}

func (br *DiscordBridge) resolveMatrixEmoji(mxc id.ContentURI, name string) string {
	if link := br.makeEmojiProxyURL(mxc, name); link != "" {
		return fmt.Sprintf("[%s](%s)", escapeDiscordLinkText(name), link)
	}
	return matrixEmojiFallback(name)
}
