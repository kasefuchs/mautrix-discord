package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.mau.fi/mautrix-discord/config"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"
)

func TestMatrixEmojiName(t *testing.T) {
	assert.Equal(t, "party", matrixEmojiName(":party:", ""))
	assert.Equal(t, "party", matrixEmojiName("", ":party:"))
	assert.Equal(t, "party", matrixEmojiName("  :party:  ", ""))
	assert.Equal(t, "emoji", matrixEmojiName("", ""))
	assert.Equal(t, "a b", matrixEmojiName(":a\nb:", ""))
}

func TestEscapeDiscordLinkText(t *testing.T) {
	assert.Equal(t, "neofox_googly_woozy", escapeDiscordLinkText("neofox_googly_woozy"))
	assert.Equal(t, `a\\b\[c\](d)`, escapeDiscordLinkText(`a\b[c](d)`))
	assert.Equal(t, `*party*`, escapeDiscordLinkText(`*party*`))
	assert.Equal(t, `<@123>`, escapeDiscordLinkText(`<@123>`))
	assert.Equal(t, ":neofox_googly_woozy:", matrixEmojiFallback("neofox_googly_woozy"))
}

func TestAppendEmojiQuery(t *testing.T) {
	base := "https://bridge.example.com/mautrix-discord/avatar/example.com/abc/checksum"
	assert.Equal(t,
		"https://bridge.example.com/mautrix-discord/avatar/example.com/abc/checksum?lossless=true&name=party&size=48",
		appendEmojiQuery(base, "party"))
}

func TestResolveMatrixEmoji(t *testing.T) {
	br := &DiscordBridge{Config: &config.Config{}}
	mxc := id.ContentURI{Homeserver: "example.com", FileID: "abc"}

	assert.Equal(t, ":party:", br.resolveMatrixEmoji(mxc, "party"))

	br.Config.Bridge.PublicAddress = "https://bridge.example.com"
	link := br.resolveMatrixEmoji(mxc, "party")
	assert.Regexp(t, `^\[party\]\(https://bridge\.example\.com/mautrix-discord/emojis/\d+\.png/example\.com/abc/[A-Za-z0-9_-]+\?lossless=true&name=party&size=48\)$`, link)

	link = br.resolveMatrixEmoji(mxc, "neofox_googly_woozy")
	assert.Contains(t, link, "[neofox_googly_woozy](")
	assert.NotContains(t, link, `\_`)

	assert.Equal(t, ":party:", br.resolveMatrixEmoji(id.ContentURI{}, "party"))
}

func TestDiscordImageConverter(t *testing.T) {
	br := &DiscordBridge{Config: &config.Config{}}
	br.Config.Bridge.PublicAddress = "https://bridge.example.com"

	assert.Equal(t, "", br.discordImageConverter("mxc://example.com/abc", ":party:", "", "", "", true))

	br.Config.Bridge.CustomEmojiMessages = true
	assert.Equal(t, "", br.discordImageConverter("mxc://example.com/abc", ":party:", "", "", "", false))
	link := br.discordImageConverter("mxc://example.com/abc", ":party:", "Party", "32", "32", true)
	assert.Regexp(t, `^\[party\]\(https://bridge\.example\.com/mautrix-discord/emojis/\d+\.png/example\.com/abc/[A-Za-z0-9_-]+\?`, link)
	assert.Equal(t, ":party:", br.discordImageConverter("https://example.com/emoji.png", ":party:", "", "", "", true))

	br.Config.Bridge.PublicAddress = ""
	assert.Equal(t, ":party:", br.discordImageConverter("mxc://example.com/abc", ":party:", "", "", "", true))
}

func TestParseMatrixHTMLWithEmoji(t *testing.T) {
	br := &DiscordBridge{Config: &config.Config{}}
	br.Config.Bridge.PublicAddress = "https://bridge.example.com"
	br.Config.Bridge.CustomEmojiMessages = true
	portal := &Portal{bridge: br}

	oldConverter := matrixHTMLParser.ImageConverter
	matrixHTMLParser.ImageConverter = br.discordImageConverter
	defer func() {
		matrixHTMLParser.ImageConverter = oldConverter
	}()

	content := &event.MessageEventContent{
		Format:        event.FormatHTML,
		FormattedBody: `<p>hi <img data-mx-emoticon src="mxc://example.com/abc" alt=":party:"> there</p>`,
	}
	parsed, _ := portal.parseMatrixHTML(content, nil)
	assert.Regexp(t, `hi \[party\]\(https://bridge\.example\.com/mautrix-discord/emojis/\d+\.png/example\.com/abc/[A-Za-z0-9_-]+\?lossless=true&name=party&size=48\) there`, parsed)
	assert.NotContains(t, parsed, "<img")

	content.FormattedBody = `<p><img data-mx-emoticon src="mxc://example.com/abc" alt=":party:"> <img data-mx-emoticon src="mxc://example.com/def" alt=":wave:"></p>`
	parsed, _ = portal.parseMatrixHTML(content, nil)
	assert.Contains(t, parsed, "[party](")
	assert.Contains(t, parsed, "[wave](")

	content.FormattedBody = `<p><img src="mxc://example.com/abc" alt="image"></p>`
	parsed, _ = portal.parseMatrixHTML(content, nil)
	assert.Equal(t, "", parsed)
}

func TestParseMatrixHTMLWithEmojiInCode(t *testing.T) {
	br := &DiscordBridge{Config: &config.Config{}}
	br.Config.Bridge.PublicAddress = "https://bridge.example.com"
	br.Config.Bridge.CustomEmojiMessages = true
	portal := &Portal{bridge: br}

	oldConverter := matrixHTMLParser.ImageConverter
	matrixHTMLParser.ImageConverter = br.discordImageConverter
	defer func() {
		matrixHTMLParser.ImageConverter = oldConverter
	}()

	content := &event.MessageEventContent{
		Format:        event.FormatHTML,
		FormattedBody: `<p><code><img data-mx-emoticon src="mxc://example.com/abc" alt=":party:"></code></p>`,
	}
	parsed, _ := portal.parseMatrixHTML(content, nil)
	assert.Contains(t, parsed, ":party:")
	assert.NotContains(t, parsed, "bridge.example.com")
}
