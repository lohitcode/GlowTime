package main

import (
	"strings"
	"testing"
	"time"

	"github.com/lohitcode/lumen/internal/mood"
	"github.com/lohitcode/lumen/light"
)

func outputRanges() light.Ranges {
	return light.Ranges{
		Brightness: light.Range{Min: 1, Max: 100},
		Temp:       light.Range{Min: 2700, Max: 6500},
	}
}

func outputTime() time.Time {
	return time.Date(2026, 11, 8, 21, 0, 0, 0, time.FixedZone("IST", 5*3600+1800))
}

func TestRenderDecisionFocus(t *testing.T) {
	d := mood.Decision{
		Model:                "jev-test",
		Activity:             "focus",
		Power:                mood.PowerOn,
		Brightness:           43,
		Temp:                 5484,
		ActivityConfidence:   1.0,
		PowerConfidence:      1.0,
		BrightnessConfidence: 0.40,
		WarmthConfidence:     0.69,
	}
	out := renderDecision("Study Lamp", "I'm watching a Prime Engine YouTube video for coding",
		light.State{On: true, Brightness: 30, Temp: 4000}, outputRanges(), d, outputTime())

	wants := []string{
		"LUMEN", "Study Lamp", "FOCUS", "100%", "Sunday 9:00 PM", "night", "deep work",
		"43%", "5484 K", "cool", "was 30%", "was 4000 K",
		"jev-test", "power 100%", "brightness 40%", "temperature 69%",
		"brightness uncertain", "Prime Engine",
	}
	for _, want := range wants {
		if !strings.Contains(out, want) {
			t.Errorf("output is missing %q:\n%s", want, out)
		}
	}
}

func TestRenderDecisionOff(t *testing.T) {
	d := mood.Decision{
		Model:              "jev-test",
		Activity:           "sleep",
		Power:              mood.PowerOff,
		ActivityConfidence: 1.0,
		PowerConfidence:    0.44,
	}
	out := renderDecision("Study Lamp", "I am going to sleep",
		light.State{On: true, Brightness: 50, Temp: 3000}, outputRanges(), d, outputTime())

	for _, want := range []string{"SLEEP", "OFF", "turned off", "power 44%", "lights out"} {
		if !strings.Contains(out, want) {
			t.Errorf("output is missing %q:\n%s", want, out)
		}
	}
	for _, unwanted := range []string{"Brightness", "Temperature", "uncertain"} {
		if strings.Contains(out, unwanted) {
			t.Errorf("off card unexpectedly contains %q:\n%s", unwanted, out)
		}
	}
}

func TestPlainDecision(t *testing.T) {
	tests := []struct {
		name   string
		before light.State
		d      mood.Decision
		want   string
	}{
		{
			name:   "on",
			before: light.State{On: true, Brightness: 30, Temp: 4000},
			d:      mood.Decision{Power: mood.PowerOn, Brightness: 43, Temp: 5484},
			want:   "Study Lamp: 43% brightness, 5484 K",
		},
		{
			name:   "leave while off",
			before: light.State{On: false},
			d:      mood.Decision{Power: mood.PowerLeave, Brightness: 43, Temp: 5484},
			want:   "Study Lamp: 43% brightness, 5484 K (power unchanged, light is off)",
		},
		{
			name:   "off",
			before: light.State{On: true},
			d:      mood.Decision{Power: mood.PowerOff},
			want:   "Study Lamp: off",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := plainDecision("Study Lamp", tc.before, tc.d); got != tc.want {
				t.Fatalf("plainDecision = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestTempLabel(t *testing.T) {
	ranges := outputRanges().Temp
	tests := map[int]string{
		2700: "amber",
		3200: "warm",
		4500: "neutral",
		5800: "cool",
		6500: "daylight",
	}
	for temp, want := range tests {
		if got := tempLabel(temp, ranges); got != want {
			t.Errorf("tempLabel(%d) = %q, want %q", temp, got, want)
		}
	}
}
