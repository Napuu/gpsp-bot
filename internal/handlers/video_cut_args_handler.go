package handlers

import (
	"log/slog"
	"strings"

	"github.com/napuu/gpsp-bot/pkg/utils"
)

type VideoCutArgsHandler struct {
	next ContextHandler
}

type videoCutResult struct {
	start, duration float64
	err             error
}

func (u *VideoCutArgsHandler) Execute(m *Context) {
	slog.Debug("Entering VideoCutArgsHandler")
	if m.action == DownloadVideo && m.url != "" {
		// Remove the entire link token, including Discord brackets or a
		// fragment that the URL extractor may have left behind.
		fields := strings.Fields(m.parsedText)
		for i, field := range fields {
			if strings.Contains(field, m.url) {
				fields = append(fields[:i], fields[i+1:]...)
				break
			}
		}
		if len(fields) > 0 {
			args := strings.Join(fields, " ")
			// Overlap the optional Mistral request with the download.
			result := make(chan videoCutResult, 1)
			m.videoCut = result
			go func() {
				start, duration, err := utils.ParseCutArgs(args)
				result <- videoCutResult{start, duration, err}
			}()
		}
	}
	u.next.Execute(m)
}

func (u *VideoCutArgsHandler) SetNext(next ContextHandler) {
	u.next = next
}
