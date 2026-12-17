package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.mau.fi/mautrix-discord/config"
	"maunium.net/go/mautrix/event"
)

func TestMatrixStickerName(t *testing.T) {
	assert.Equal(t, "Fox Donut", matrixStickerName("Fox Donut"))
	assert.Equal(t, "Fox Donut", matrixStickerName("  Fox Donut  "))
	assert.Equal(t, "party", matrixStickerName(":party:"))
	assert.Equal(t, "a b", matrixStickerName("a\nb"))
	assert.Equal(t, "sticker", matrixStickerName(""))
}

func TestAppendStickerQuery(t *testing.T) {
	base := "https://bridge.example.com/mautrix-discord/avatar/example.com/abc/checksum"
	assert.Equal(t,
		"https://bridge.example.com/mautrix-discord/avatar/example.com/abc/checksum?lossless=true&name=Fox+Donut&size=160",
		appendMediaProxyQuery(base, "Fox Donut", DiscordStickerProxySize))
}

func TestResolveMatrixSticker(t *testing.T) {
	br := &DiscordBridge{Config: &config.Config{}}
	content := &event.MessageEventContent{
		Body: "Fox Donut",
		URL:  "mxc://example.com/abc",
	}

	assert.Equal(t, "", br.resolveMatrixSticker(content))

	br.Config.Bridge.PublicAddress = "https://bridge.example.com"
	assert.Equal(t, "", br.resolveMatrixSticker(content))

	br.Config.Bridge.CustomStickerMessages = true
	link := br.resolveMatrixSticker(content)
	assert.Regexp(t, `^\[Fox Donut\]\(https://bridge\.example\.com/mautrix-discord/stickers/\d+\.png/example\.com/abc/[A-Za-z0-9_-]+\?lossless=true&name=Fox\+Donut&size=160\)$`, link)

	content.Body = "Fox [Donut]"
	link = br.resolveMatrixSticker(content)
	assert.Regexp(t, `^\[Fox \\\[Donut\\\]\]\(https://bridge\.example\.com/mautrix-discord/stickers/\d+\.png/example\.com/abc/[A-Za-z0-9_-]+\?`, link)

	content.Body = "neofox_googly_woozy"
	link = br.resolveMatrixSticker(content)
	assert.Regexp(t, `^\[neofox_googly_woozy\]\(https://bridge\.example\.com/mautrix-discord/stickers/\d+\.png/example\.com/abc/[A-Za-z0-9_-]+\?`, link)

	content.URL = "https://example.com/sticker.png"
	assert.Equal(t, "", br.resolveMatrixSticker(content))

	content.URL = "mxc://example.com/abc"
	content.File = &event.EncryptedFileInfo{}
	assert.Equal(t, "", br.resolveMatrixSticker(content))

	content.File = nil
	br.Config.Bridge.PublicAddress = ""
	assert.Equal(t, "", br.resolveMatrixSticker(content))
}
