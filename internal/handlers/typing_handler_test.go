package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	tele "gopkg.in/telebot.v4"
)

type typingTestHandler struct {
	mockHandler
	run func(*Context)
}

func (h *typingTestHandler) Execute(m *Context) {
	h.run(m)
}

func TestTelegramTypingRefreshAfterTimeout(t *testing.T) {
	type chatActionRequest struct {
		form url.Values
		done <-chan struct{}
	}
	requests := make(chan chatActionRequest, 3)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/botfake/sendChatAction" {
			t.Errorf("unexpected Telegram request: %s %s", r.Method, r.URL.Path)
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("failed to parse chat action: %v", err)
		}
		select {
		case requests <- chatActionRequest{r.PostForm, r.Context().Done()}:
		case <-t.Context().Done():
		}
		select {
		case <-r.Context().Done():
		case <-t.Context().Done():
		}
	}))
	t.Cleanup(server.Close)
	bot, err := tele.NewBot(tele.Settings{URL: server.URL, Token: "fake", Offline: true})
	if err != nil {
		t.Fatal(err)
	}
	m := &Context{
		Service: Telegram,
		action:  DownloadVideo,
		chatId:  "-100123",
		Telebot: bot,
		TelebotContext: bot.NewContext(tele.Update{Message: &tele.Message{
			Chat: &tele.Chat{ID: -100123}, ThreadID: 42,
		}}),
	}
	finish := make(chan struct{})
	handler := &TypingHandler{next: &typingTestHandler{run: func(m *Context) {
		m.originalVideoPath = "video.mp4"
		select {
		case <-finish:
		case <-t.Context().Done():
		}
	}}}
	handlerDone := make(chan struct{})
	go func() {
		defer close(handlerDone)
		handler.Execute(m)
	}()
	t.Cleanup(func() { <-handlerDone })

	awaitRequest := func(timeout time.Duration) chatActionRequest {
		t.Helper()
		select {
		case req := <-requests:
			if req.form.Get("chat_id") != "-100123" || req.form.Get("message_thread_id") != "42" ||
				req.form.Get("action") != string(tele.UploadingVideo) {
				t.Errorf("unexpected chat action parameters: %v", req.form)
			}
			return req
		case <-time.After(timeout):
			t.Fatal("timed out waiting for the Telegram chat action")
			return chatActionRequest{}
		}
	}
	awaitCancellation := func(done <-chan struct{}, timeout time.Duration) {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), timeout)
		defer cancel()
		select {
		case <-done:
		case <-ctx.Done():
			t.Fatal("Telegram chat action request was not canceled")
		}
	}

	first := awaitRequest(2 * time.Second)
	awaitCancellation(first.done, 3*time.Second)
	second := awaitRequest(3 * time.Second)
	close(finish)
	awaitCancellation(second.done, time.Second)
}
