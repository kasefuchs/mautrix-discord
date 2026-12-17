package main

import (
	"strings"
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
	assert.True(t, strings.HasPrefix(link, "[Fox Donut](https://bridge.example.com/mautrix-discord/avatar/example.com/abc/"))
	assert.True(t, strings.HasSuffix(link, "?lossless=true&name=Fox+Donut&size=160)"))

	content.Body = "Fox [Donut]"
	link = br.resolveMatrixSticker(content)
	assert.True(t, strings.HasPrefix(link, `[Fox \[Donut\]](https://bridge.example.com/mautrix-discord/avatar/example.com/abc/`))

	content.Body = "neofox_googly_woozy"
	link = br.resolveMatrixSticker(content)
	assert.True(t, strings.HasPrefix(link, "[neofox_googly_woozy](https://bridge.example.com/mautrix-discord/avatar/example.com/abc/"))

	content.URL = "https://example.com/sticker.png"
	assert.Equal(t, "", br.resolveMatrixSticker(content))

	content.URL = "mxc://example.com/abc"
	content.File = &event.EncryptedFileInfo{}
	assert.Equal(t, "", br.resolveMatrixSticker(content))

	content.File = nil
	br.Config.Bridge.PublicAddress = ""
	assert.Equal(t, "", br.resolveMatrixSticker(content))
}
