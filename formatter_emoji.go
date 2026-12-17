package main

import (
	"strings"

	"maunium.net/go/mautrix/id"
)

func (br *DiscordBridge) discordImageConverter(src, alt, title, width, height string, isEmoji bool) string {
	if !isEmoji || br == nil || br.Config == nil || !br.Config.Bridge.CustomEmojiMessages {
		return ""
	}
	name := matrixEmojiName(alt, title)
	var mxc id.ContentURI
	if parsed, err := id.ParseContentURI(src); err == nil {
		mxc = parsed
	}
	return br.resolveMatrixEmoji(mxc, name)
}

func matrixEmojiName(alt, title string) string {
	name := strings.TrimSpace(alt)
	if name == "" {
		name = strings.TrimSpace(title)
	}
	name = strings.Trim(name, ":")
	name = strings.NewReplacer("\n", " ", "\r", " ").Replace(name)
	name = strings.TrimSpace(name)
	if name == "" {
		return "emoji"
	}
	return name
}

var discordLinkTextEscaper = strings.NewReplacer(
	`[`, `\[`,
	`]`, `\]`,
	`(`, `\(`,
	`)`, `\)`,
)

func escapeDiscordLinkText(text string) string {
	return discordLinkTextEscaper.Replace(escapeDiscordMarkdown(text))
}

func matrixEmojiFallback(name string) string {
	if name == "" {
		name = "emoji"
	}
	return escapeDiscordMarkdown(":" + name + ":")
}
