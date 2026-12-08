package handlers

import (
	"context"
	"log/slog"
	"time"

	"github.com/bwmarrin/discordgo"
	tele "gopkg.in/telebot.v4"
)

type TypingHandler struct {
	next ContextHandler
}

func (t *TypingHandler) Execute(m *Context) {
	slog.Debug("Entering TypingHandler")
	if m.action != "" {
		var notify func(context.Context) error
		interval := 4 * time.Second

		switch m.Service {
		case Telegram:
			interval = 3 * time.Second
			endpoint := m.Telebot.URL + "/bot" + m.Telebot.Token + "/sendChatAction"
			chatID := m.chatId
			threadID := m.TelebotContext.ThreadID()
			action := tele.Typing
			if m.action == DownloadVideo {
				action = tele.UploadingVideo
			}
			notify = func(ctx context.Context) error {
				return sendTelegramChatAction(ctx, endpoint, chatID, threadID, action)
			}
		case Discord:
			session, chatID := m.DiscordSession, m.chatId
			notify = func(ctx context.Context) error {
				return session.ChannelTyping(chatID, discordgo.WithContext(ctx))
			}
		}

		if notify != nil {
			ctx, cancel := context.WithCancel(context.Background())
			m.stopTyping = cancel
			defer cancel()
			go func() {
				ticker := time.NewTicker(interval)
				defer ticker.Stop()

				for ctx.Err() == nil {
					if err := notify(ctx); err != nil && ctx.Err() == nil {
						slog.Warn("Failed to send chat action", "error", err)
					}
					select {
					case <-ctx.Done():
						return
					case <-ticker.C:
					}
				}
			}()
		}
	}

	t.next.Execute(m)
}

func (t *TypingHandler) SetNext(next ContextHandler) {
	t.next = next
}
