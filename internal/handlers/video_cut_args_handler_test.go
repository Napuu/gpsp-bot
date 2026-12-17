package handlers

import (
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func runVideoTrim(t *testing.T, command, source string) *Context {
	t.Helper()
	t.Setenv("ENABLED_FEATURES", "dl")
	t.Setenv("MISTRAL_TOKEN", "")
	t.Setenv("ALWAYS_RE_ENCODE", "false")
	ctx := &Context{rawText: command, finalVideoPath: source, id: "123"}
	response := &ConstructTextResponseHandler{next: &mockHandler{}}
	nag := &MarkForNaggingHandler{next: response}
	post := &VideoPostprocessingHandler{next: nag}
	cut := &VideoCutArgsHandler{next: post}
	url := &URLParsingHandler{next: cut}
	(&GenericMessageHandler{next: url}).Execute(ctx)
	return ctx
}

func TestVideoCutNoArgs(t *testing.T) {
	for _, cmd := range []string{"/dl https://example.com/a", "/dl <https://example.com/a#t=10>", "/ping"} {
		if ctx := runVideoTrim(t, cmd, ""); ctx.videoCut != nil {
			t.Errorf("%s unexpectedly triggered trimming", cmd)
		}
	}
}

func TestVideoCutFailure(t *testing.T) {
	for _, args := range []string{"6-2", "unknown wording"} {
		ctx := runVideoTrim(t, "/dl https://example.com/a "+args, "original.mp4")
		if ctx.finalVideoPath != "" || !ctx.videoCutFailed || !strings.Contains(ctx.textResponse, "Leikkaus") || ctx.replyToId != ctx.id {
			t.Errorf("%q: expected trim failure reply without video, got %q and %q", args, ctx.textResponse, ctx.finalVideoPath)
		}
	}
}

func TestVideoCutFFmpeg(t *testing.T) {
	for _, tool := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s unavailable", tool)
		}
	}
	// Only the last five seconds are white, so we can verify end-relative seeks.
	src := filepath.Join(t.TempDir(), "source.mp4")
	if out, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "color=black:size=128x96:rate=25:duration=10,drawbox=color=white:t=fill:enable='gte(t,5)'", src).CombinedOutput(); err != nil {
		t.Fatalf("creating test clip: %v: %s", err, out)
	}
	for _, tc := range []struct {
		command string
		seconds float64
		fromEnd bool
	}{
		{"/dl https://example.com/a 2-", 8, false},
		{"/dl https://example.com/a 2s-5s", 3, false},
		{"/dl vikat 2 sekuntia https://example.com/a", 2, true},
		{"/dl https://example.com/a last 5 seconds", 5, true},
		{"/dl https://example.com/a -5s", 5, true},
		{"/dl https://example.com/a ekat 1,5s", 1.5, false},
		{"/dl https://example.com/a 12-", 0, false},
	} {
		t.Run(tc.command, func(t *testing.T) {
			ctx := runVideoTrim(t, tc.command, src)
			if tc.seconds == 0 {
				if !ctx.videoCutFailed || ctx.finalVideoPath != "" {
					t.Fatal("expected out-of-bounds trim to fail")
				}
				return
			}
			if tc.fromEnd {
				frame, err := exec.Command("ffmpeg", "-v", "error", "-i", ctx.finalVideoPath, "-frames:v", "1", "-vf", "scale=1:1", "-pix_fmt", "gray", "-f", "rawvideo", "-").Output()
				if err != nil || len(frame) != 1 || frame[0] < 200 {
					t.Fatalf("expected a white first frame from the last five seconds, got %v (%v)", frame, err)
				}
			}
			out, err := exec.Command("ffprobe", "-v", "error", "-show_entries", "format=duration", "-of", "csv=p=0", ctx.finalVideoPath).Output()
			if err != nil {
				t.Fatal(err)
			}
			got, err := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
			if err != nil || got < tc.seconds-0.041 || got > tc.seconds+0.041 {
				t.Errorf("duration %s, want %v seconds within one frame", out, tc.seconds)
			}
		})
	}
}
