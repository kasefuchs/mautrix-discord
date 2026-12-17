package main

import (
	"fmt"
	"strings"

	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"
)

const DiscordStickerProxySize = 160

func matrixStickerName(body string) string {
	name := strings.TrimSpace(body)
	name = strings.Trim(name, ":")
	name = strings.NewReplacer("\n", " ", "\r", " ").Replace(name)
	name = strings.TrimSpace(name)
	if name == "" {
		return "sticker"
	}
	return name
}

func (br *DiscordBridge) makeStickerProxyURL(mxc id.ContentURI, name string) string {
	if br == nil || br.Config == nil || br.Config.Bridge.PublicAddress == "" || mxc.IsEmpty() {
		return ""
	}
	base := br.makeMediaProxyURLForPrefix(mxc, mediaProxyPrefixStickers)
	if base == "" {
		return ""
	}
	return appendMediaProxyQuery(base, name, DiscordStickerProxySize)
}

func (br *DiscordBridge) resolveMatrixSticker(content *event.MessageEventContent) string {
	if br == nil || br.Config == nil || !br.Config.Bridge.CustomStickerMessages || content == nil {
		return ""
	}
	if content.File != nil {
		return ""
	}
	mxc, err := content.URL.Parse()
	if err != nil {
		return ""
	}
	name := matrixStickerName(content.Body)
	link := br.makeStickerProxyURL(mxc, name)
	if link == "" {
		return ""
	}
	return fmt.Sprintf("[%s](%s)", escapeDiscordLinkText(name), link)
}
