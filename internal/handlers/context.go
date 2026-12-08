package handlers

import (
	"context"
	"time"

	dg "github.com/bwmarrin/discordgo"
	"github.com/napuu/gpsp-bot/pkg/utils"
	tele "gopkg.in/telebot.v4"
)

type Service int

const (
	Telegram Service = iota + 1
	Discord
	// Matrix // not supported, perhaps at one point
)

type ContextHandler interface {
	Execute(*Context)
	SetNext(ContextHandler)
}

type Action string
type ActionDescription string

const (
	Tuplilla      Action = "tuplilla"
	DownloadVideo Action = "dl"
	Ping          Action = "ping"
	Euribor       Action = "euribor"
	Version       Action = "version"
	Stats         Action = "stats"
	Happener      Action = "happener"
)

var ActionMap = map[Action]ActionDescription{
	Tuplilla:      "Tuplilla...",
	DownloadVideo: "Lataa video",
	Euribor:       "Tuoreet Euribor-korot",
	Ping:          "Ping",
	Version:       "Version",
	Stats:         "Videopostaajien tilastot",
	Happener:      "Teksti-TV-sivu",
}

type Context struct {
	Service Service
	// The original message without any parsing
	// (except on Telegram events, the possible "@<botname>"" is removed)
	rawText string
	// Message without action string and
	// possibly related prefixes or suffixes
	parsedText string
	id         string // Some services use string, some int, some int64. They're now strings at our context.
	replyToId  string
	// Must store separate from replyToId as
	// replyToId = 0 might refer to first message
	// or to no message at all
	shouldReplyToMessage bool
	isReply              bool
	chatId               string
	chatUsername         string
	guildId              string
	// Image-specific reply fields (used when repost image needs different reply target than video)
	imageShouldReplyToMessage bool
	imageReplyToId            string
	action                    Action
	url                       string
	// When true, suppress link previews / embeds on the outgoing text response.
	// Used by /stats where URLs are informational and auto-expanding them would
	// dominate the message.
	disableWebPreview bool

	stopTyping         context.CancelFunc
	gotDubz            bool
	gotHyvaSuomi       bool
	dubzNegation       chan string
	lastCubeThrownTime time.Time

	rates utils.EuriborRateEntry

	TelebotContext tele.Context
	Telebot        *tele.Bot

	DiscordSession *dg.Session
	DiscordMessage *dg.MessageCreate

	originalVideoPath string

	// Location of the video that is finally sent.
	// Different handlers might edit this during the processing.
	finalVideoPath                string
	finalImagePath                string
	textResponse                  string
	sendVideoSucceeded            bool
	startSeconds                  chan float64
	durationSeconds               chan float64
	cutVideoArgsParsed            chan bool
	shouldDeleteOriginalMessage   bool
	shouldNagAboutOriginalMessage bool

	isRepost                 bool
	repostOriginalMessageIds []string

	// Pending fingerprint data to be stored after message is sent
	// We know the group ID and the database path, but
	// the message ID is only known after the message is sent.
	pendingFingerprintDbPath  string
	pendingFingerprintGroupId string
	pendingFingerprint        []byte
	pendingOCRText            string

	// Video stats tracking
	posterUserId   string
	posterUsername string
	botMessageId   string
}
