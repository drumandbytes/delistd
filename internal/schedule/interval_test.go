// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package schedule

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/config"
)

func TestSlotsFollowTheInterval(t *testing.T) {
	for hours, want := range map[int][]int{
		0:  {0, 6, 12, 18}, // default
		6:  {0, 6, 12, 18},
		1:  {0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23},
		4:  {0, 4, 8, 12, 16, 20},
		12: {0, 12},
		24: {0},
		5:  {0, 6, 12, 18}, // does not divide a day: the default, not uneven slots
		-3: {0, 6, 12, 18},
	} {
		if got := slotsFor(hours); !slices.Equal(got, want) {
			t.Errorf("slotsFor(%d) = %v, want %v", hours, got, want)
		}
	}
}

func TestEveryAndIntervalFor(t *testing.T) {
	for hours, want := range map[int]struct {
		every string
		d     time.Duration
	}{
		0:  {"every 6 hours", 6 * time.Hour},
		1:  {"every hour", time.Hour},
		8:  {"every 8 hours", 8 * time.Hour},
		24: {"every 24 hours", 24 * time.Hour},
		7:  {"every 6 hours", 6 * time.Hour},
	} {
		if got := EveryFor(hours); got != want.every {
			t.Errorf("EveryFor(%d) = %q, want %q", hours, got, want.every)
		}
		if got := IntervalFor(hours); got != want.d {
			t.Errorf("IntervalFor(%d) = %s, want %s", hours, got, want.d)
		}
	}
}

func TestNextOSRunEvery(t *testing.T) {
	loc := time.UTC
	for _, tc := range []struct {
		now   time.Time
		hours int
		want  string
	}{
		{time.Date(2026, 5, 1, 9, 0, 0, 0, loc), 4, "2026-05-01 12:07"},
		{time.Date(2026, 5, 1, 20, 8, 0, 0, loc), 4, "2026-05-02 00:07"},
		{time.Date(2026, 5, 1, 9, 0, 0, 0, loc), 24, "2026-05-02 00:07"},
		{time.Date(2026, 5, 1, 9, 0, 0, 0, loc), 0, "2026-05-01 12:07"},
	} {
		if got := NextOSRunEvery(tc.now, tc.hours).Format("2006-01-02 15:04"); got != tc.want {
			t.Errorf("NextOSRunEvery(%s, %d) = %s, want %s", tc.now, tc.hours, got, tc.want)
		}
	}
}

func TestJobFilesFollowTheInterval(t *testing.T) {
	job := Job{Exe: "/usr/local/bin/delistd", ConfigPath: "/home/u/.delistd/config.yaml", LogPath: "/home/u/.delistd/auto.log", Hours: 4}
	plist := renderPlist(job)
	if n := strings.Count(plist, "<key>Hour</key>"); n != 6 {
		t.Errorf("a 4-hour plist has %d slots, want 6", n)
	}
	_, timer := renderSystemd(job)
	if !strings.Contains(timer, "OnCalendar=*-*-* 00/4:07:00") || !strings.Contains(timer, "Run Delistd every 4 hours") {
		t.Errorf("timer for 4 hours:\n%s", timer)
	}
	_, daily := renderSystemd(Job{Exe: "x", ConfigPath: "c", Hours: 24})
	if !strings.Contains(daily, "OnCalendar=*-*-* 00:07:00") {
		t.Errorf("a daily timer:\n%s", daily)
	}
	_, def := renderSystemd(Job{Exe: "x", ConfigPath: "c"})
	if !strings.Contains(def, "00/6:07:00") {
		t.Errorf("the default timer is not 6-hourly:\n%s", def)
	}
}

func TestScheduleHoursFallsBackToTheDefault(t *testing.T) {
	cfg := &config.Config{Schedule: config.Schedule{IntervalHours: 3}}
	if got := cfg.Schedule.Hours(); got != 3 {
		t.Fatalf("Hours = %d", got)
	}
	if got := (config.Schedule{IntervalHours: 5}).Hours(); got != config.DefaultIntervalHours {
		t.Errorf("an interval that does not divide a day gave %d, want the default", got)
	}
}
