package handlers

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	tele "gopkg.in/telebot.v4"
)

func sendTelegramChatAction(ctx context.Context, endpoint, chatID string, threadID int, action tele.ChatAction) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	form := url.Values{"chat_id": {chatID}, "action": {string(action)}}
	if threadID != 0 {
		form.Set("message_thread_id", strconv.Itoa(threadID))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return errors.New("invalid Telegram chat action URL")
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		// http.Client includes the URL (and bot token) in its error.
		return errors.Unwrap(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Telegram chat action returned HTTP %d", resp.StatusCode)
	}
	_, err = io.Copy(io.Discard, resp.Body)
	return err
}
