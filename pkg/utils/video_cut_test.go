package utils

import "testing"

func TestParseCutArgsLocal(t *testing.T) {
	t.Setenv("MISTRAL_TOKEN", "")
	for _, tc := range []struct {
		input           string
		start, duration float64
	}{
		{"2-", 2, 0},
		{"5", 0, 5},
		{"2-5", 2, 3},
		{"20s-45s-", 20, 25},
		{"0:30 – 1:05", 30, 35},
		{"1:02:03.5-1:02:06", 3723.5, 2.5},
		{"1m3.5s-", 63.5, 0},
		{"from 3 seconds to 10 seconds", 3, 7},
		{"from 1:30 for 5s", 90, 5},
		{"from 0:25", 25, 0},
		{"30s eteenpäin", 30, 0},
		{"ekat 6m8s", 0, 368},
		{"vikat 2m34s", -154, 0},
		{"last 15s", -15, 0},
		{"last 5 seconds", -5, 0},
		{"-5", -5, 0},
		{"-5s", -5, 0},
		{"-0:02.5", -2.5, 0},
		{"viimeinen minuutti", -60, 0},
		{"first second", 0, 1},
		{"  OTA  VIKAT   15 sekuntia! ", -15, 0},
		{"leikkaa ensimmäiset 2,5 sekuntia", 0, 2.5},
		{"viimeiset viisi sekuntia", -5, 0},
		{"please keep the first ten seconds", 0, 10},
		{"first 1 minute 5 seconds", 0, 65},
		{"lopusta 2 minuuttia", -120, 0},
		{"15 sekkaa alusta", 0, 15},
		{"3 s lopusta", -3, 0},
	} {
		t.Run(tc.input, func(t *testing.T) {
			start, duration, err := ParseCutArgs(tc.input)
			if err != nil || start != tc.start || duration != tc.duration {
				t.Fatalf("got (%v, %v, %v), want (%v, %v, nil)", start, duration, err, tc.start, tc.duration)
			}
		})
	}
}

func TestParseCutArgsInvalid(t *testing.T) {
	t.Setenv("MISTRAL_TOKEN", "")
	for _, input := range []string{"", "5-2", "3-3", "2--", "-0", "--5", "0-", "0:60-", "1:60:00-", "from 5 for 0s", "last 0s", "first 3s or last 4s"} {
		if _, _, err := ParseCutArgs(input); err == nil {
			t.Errorf("%q: expected error", input)
		}
	}
}
