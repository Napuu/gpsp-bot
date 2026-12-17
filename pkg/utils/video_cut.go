package utils

import (
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
)

var (
	errInvalidCut = errors.New("invalid video trim")
	trimPrefix    = regexp.MustCompile(`^(?:please )?(?:(?:trim|cut|keep|leikkaa|ota|jätä) )?(?:the )?`)
	rangeParts    = regexp.MustCompile(`^(?:from )?(.+?) *(-| to | until | for ) *(.*)$`)
	clockTime     = regexp.MustCompile(`^(?:([0-9]+):)?([0-9]+):([0-5]?[0-9](?:\.[0-9]+)?)$`)
	unitTime      = regexp.MustCompile(`^(?:([0-9]+(?:\.[0-9]+)?) *(?:minutes?|minuuttia|minuutti|mins?|m) *)?(?:([0-9]+(?:\.[0-9]+)?) *(?:seconds?|sekuntia|sekunti|sekkaa|secs?|sek|s)?)?$`)
	numericCut    = regexp.MustCompile(`^[0-9.: smh-]+$`)
)

// ParseCutArgs returns the start and duration in seconds. A negative start
// counts from the end of the video. Zero duration means continue to the end.
func ParseCutArgs(msg string) (float64, float64, error) {
	s := strings.Join(strings.Fields(strings.ToLower(msg)), " ")
	s = strings.NewReplacer(",", ".", "–", "-", "—", "-", "−", "-").Replace(s)
	s = strings.TrimRight(s, ".!?")
	s = trimPrefix.ReplaceAllString(s, "")
	s = strings.TrimSuffix(s, " please")

	if tail, ok := strings.CutPrefix(s, "-"); ok {
		if n, valid := parseTimestamp(strings.TrimSpace(tail)); valid {
			return checkedCut(-n, 0)
		}
		return 0, 0, errInvalidCut
	}
	if m := rangeParts.FindStringSubmatch(s); m != nil {
		start, ok := parseTimestamp(m[1])
		if ok && m[2] == "-" && m[3] == "" {
			return checkedCut(start, 0)
		}
		// Also accept the historical "20s-45s-" spelling.
		right := m[3]
		if m[2] == "-" {
			right = strings.TrimSuffix(right, "-")
		}
		if end, valid := parseTimestamp(right); ok && valid {
			if m[2] != " for " {
				end -= start
			}
			if end <= 0 {
				return 0, 0, errInvalidCut
			}
			return checkedCut(start, end)
		}
	} else {
		first, rest, _ := strings.Cut(s, " ")
		if n, ok := parseTimestamp(rest); ok {
			switch first {
			case "first", "ekat", "eka", "ensimmäiset", "ensimmäinen", "alusta":
				return checkedCut(0, n)
			case "last", "vikat", "vika", "viimeiset", "viimiset", "viimeinen", "lopusta":
				return checkedCut(-n, 0)
			case "from":
				return checkedCut(n, 0)
			}
		}
		if i := strings.LastIndexByte(s, ' '); i >= 0 {
			if n, ok := parseTimestamp(s[:i]); ok {
				switch s[i+1:] {
				case "alusta":
					return checkedCut(0, n)
				case "lopusta":
					return checkedCut(-n, 0)
				case "eteenpäin", "alkaen", "onward", "onwards":
					return checkedCut(n, 0)
				}
			}
		}
		if n, ok := parseTimestamp(s); ok {
			return checkedCut(0, n)
		}
	}
	// Don't ask the model to guess a correction for malformed timestamps.
	if s == "" || numericCut.MatchString(s) {
		return 0, 0, errInvalidCut
	}
	return parseCutWithMistral(msg)
}

var numberWords = map[string]string{
	"one": "1", "two": "2", "three": "3", "four": "4", "five": "5",
	"six": "6", "seven": "7", "eight": "8", "nine": "9", "ten": "10",
	"yksi": "1", "kaksi": "2", "kolme": "3", "neljä": "4", "viisi": "5",
	"kuusi": "6", "seitsemän": "7", "kahdeksan": "8", "yhdeksän": "9", "kymmenen": "10",
}

func parseTimestamp(s string) (float64, bool) {
	if s == "" {
		return 0, false
	}
	switch s {
	case "minuutti", "minute":
		return 60, true
	case "sekunti", "second":
		return 1, true
	}
	if word, unit, found := strings.Cut(s, " "); found {
		if digit, ok := numberWords[word]; ok {
			s = digit + " " + unit
		}
	}
	parts := clockTime.FindStringSubmatch(s)
	if parts != nil && parts[1] != "" {
		minutes, err := strconv.Atoi(parts[2])
		if err != nil || minutes >= 60 {
			return 0, false
		}
	}
	if parts == nil {
		parts = unitTime.FindStringSubmatch(s)
		if parts == nil {
			return 0, false
		}
	}
	var seconds float64
	for _, part := range parts[1:] {
		seconds *= 60
		if part != "" {
			n, err := strconv.ParseFloat(part, 64)
			if err != nil {
				return 0, false
			}
			seconds += n
		}
	}
	return seconds, true
}

func checkedCut(start, duration float64) (float64, float64, error) {
	if math.IsInf(start, 0) || math.IsInf(duration, 0) || duration < 0 || (start == 0 && duration == 0) {
		return 0, 0, errInvalidCut
	}
	return start, duration, nil
}
