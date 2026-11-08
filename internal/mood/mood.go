// Package mood turns a natural-language lighting request into a typed Jev
// decision and applies it to a light. Jev only answers the declared questions
// (power, activity, brightness, warmth); the mapping from those typed answers
// to hardware values is deterministic Go code.
package mood

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/lohitcode/lumen/internal/jev"
	"github.com/lohitcode/lumen/light"
)

const (
	PowerOn    = "on"
	PowerOff   = "off"
	PowerLeave = "leave"
)

const (
	powerQuestion      = "power"
	activityQuestion   = "activity"
	brightnessQuestion = "brightness"
	warmthQuestion     = "warmth"
)

var (
	brightnessLevels = []string{
		"Very dim, barely visible",
		"Dim and soft",
		"Comfortable, medium light",
		"Bright and clear",
		"Maximum brightness",
	}
	warmthLevels = []string{
		"Very warm, candle-like amber",
		"Warm, cozy evening light",
		"Neutral white",
		"Cool, crisp light",
		"Daylight, very cool",
	}
)

// Client is the subset of the Jev client the mood package needs. It is an
// interface so the decision mapping can be tested without a network call.
type Client interface {
	Ask(ctx context.Context, state any, questions map[string]jev.Question) (jev.Response, error)
}

// Decision is a typed lighting choice returned by Jev.
type Decision struct {
	Model    string
	Activity string
	Power    string
	// Brightness is a percentage; Temp is white temperature in kelvin.
	Brightness int
	Temp       int

	ActivityConfidence   float64
	PowerConfidence      float64
	BrightnessConfidence float64
	WarmthConfidence     float64
}

// Ask sends the request and the light's current state to Jev and converts its
// typed answers into concrete hardware values.
func Ask(ctx context.Context, c Client, request string, current light.State, ranges light.Ranges, now time.Time) (Decision, error) {
	request = strings.TrimSpace(request)
	if request == "" {
		return Decision{}, errors.New("mood: request is empty")
	}
	if c == nil {
		return Decision{}, errors.New("mood: Jev client is required")
	}
	if ranges.Brightness.Min > ranges.Brightness.Max || ranges.Temp.Min > ranges.Temp.Max {
		return Decision{}, errors.New("mood: invalid hardware ranges")
	}

	resp, err := c.Ask(ctx, stateFor(request, current, ranges, now), questions())
	if err != nil {
		return Decision{}, err
	}
	return decisionFrom(resp, ranges)
}

func stateFor(request string, current light.State, ranges light.Ranges, now time.Time) map[string]any {
	currentState := map[string]any{
		"on":                 current.On,
		"brightness_percent": current.Brightness,
	}
	if current.Temp > 0 {
		currentState["temp_k"] = current.Temp
	}
	return map[string]any{
		"request":     request,
		"local_time":  now.Format(time.RFC3339),
		"day_of_week": now.Weekday().String(),
		"time_of_day": TimeOfDay(now.Hour()),
		"timezone":    now.Format("MST"),
		"current":     currentState,
		"hardware_ranges": map[string]any{
			"brightness_percent": []int{ranges.Brightness.Min, ranges.Brightness.Max},
			"temp_k":             []int{ranges.Temp.Min, ranges.Temp.Max},
		},
	}
}

// TimeOfDay gives Jev a human-readable clock context alongside the timestamp.
func TimeOfDay(hour int) string {
	switch {
	case hour < 5:
		return "late night"
	case hour < 9:
		return "early morning"
	case hour < 12:
		return "morning"
	case hour < 17:
		return "afternoon"
	case hour < 21:
		return "evening"
	default:
		return "night"
	}
}

func questions() map[string]jev.Question {
	return map[string]jev.Question{
		powerQuestion: {
			Type: "choice",
			Instructions: "After applying the requested mood, should the lamp be on, off, or unchanged? " +
				"Consider the local time and the current light state. " +
				"Choose on whenever the user is asking for a lighting mood or adjustment, even if the lamp is currently off. " +
				"Choose off only when the user explicitly wants the lamp off. " +
				"Choose leave only when the user explicitly wants the power state untouched.",
			Criteria: map[string]string{
				PowerOn:    "Turn the lamp on and apply the requested lighting",
				PowerOff:   "Turn the lamp off",
				PowerLeave: "Leave the power state exactly as it is",
			},
		},
		activityQuestion: {
			Type:         "choice",
			Instructions: "Which activity best describes what the user is doing or wants to do, given the local time and the request?",
			Criteria: map[string]string{
				"focus":    "Deep work, studying, or concentration",
				"reading":  "Reading a book or screen",
				"eating":   "Eating or dining",
				"relaxing": "Relaxing, winding down, or socializing",
				"sleep":    "Going to sleep or sleeping",
				"movie":    "Watching a movie or TV",
				"morning":  "Waking up or starting the day",
				"other":    "None of the above or unclear",
			},
		},
		brightnessQuestion: {
			Type:         "score",
			Instructions: "How bright should the lamp be for this request? Consider the local time, the current light state, and the activity.",
			Criteria:     brightnessLevels,
		},
		warmthQuestion: {
			Type:         "score",
			Instructions: "How warm or cool should the white light be? Consider the local time and activity; warmer is usually better at night. Lower is warmer, higher is cooler.",
			Criteria:     warmthLevels,
		},
	}
}

func decisionFrom(resp jev.Response, ranges light.Ranges) (Decision, error) {
	power, err := choiceAnswer(resp, powerQuestion)
	if err != nil {
		return Decision{}, err
	}
	if power != PowerOn && power != PowerOff && power != PowerLeave {
		return Decision{}, fmt.Errorf("mood: unexpected power choice %q", power)
	}

	d := Decision{Model: resp.Model, Power: power, PowerConfidence: confidence(resp, powerQuestion)}
	if activity, err := choiceAnswer(resp, activityQuestion); err == nil {
		d.Activity = activity
		d.ActivityConfidence = confidence(resp, activityQuestion)
	}
	if d.Power == PowerOff {
		return d, nil
	}

	brightness, err := scoreAnswer(resp, brightnessQuestion)
	if err != nil {
		return Decision{}, err
	}
	warmth, err := scoreAnswer(resp, warmthQuestion)
	if err != nil {
		return Decision{}, err
	}

	d.Brightness = scoreValue(brightness, len(brightnessLevels), ranges.Brightness)
	d.Temp = scoreValue(warmth, len(warmthLevels), ranges.Temp)
	d.BrightnessConfidence = confidence(resp, brightnessQuestion)
	d.WarmthConfidence = confidence(resp, warmthQuestion)
	return d, nil
}

func choiceAnswer(resp jev.Response, key string) (string, error) {
	a, ok := resp.Answers[key]
	if !ok {
		return "", fmt.Errorf("mood: Jev returned no %s answer", key)
	}
	if a.Type != "" && a.Type != "choice" {
		return "", fmt.Errorf("mood: %s answer has type %q, want choice", key, a.Type)
	}
	if a.Choice == "" {
		return "", fmt.Errorf("mood: Jev returned an empty %s choice", key)
	}
	return a.Choice, nil
}

func scoreAnswer(resp jev.Response, key string) (float64, error) {
	a, ok := resp.Answers[key]
	if !ok {
		return 0, fmt.Errorf("mood: Jev returned no %s answer", key)
	}
	if a.Type != "" && a.Type != "score" {
		return 0, fmt.Errorf("mood: %s answer has type %q, want score", key, a.Type)
	}
	if math.IsNaN(a.Score) || math.IsInf(a.Score, 0) {
		return 0, fmt.Errorf("mood: %s answer is not a finite score", key)
	}
	return a.Score, nil
}

func confidence(resp jev.Response, key string) float64 {
	return resp.Answers[key].Confidence
}

// scoreValue maps a Jev score position (0..levels-1, possibly fractional) onto
// a hardware range. The scale is linear, so a mid-level answer gives a
// mid-range value and the extremes reach the hardware limits exactly.
func scoreValue(score float64, levels int, r light.Range) int {
	if levels < 2 {
		return r.Clamp(r.Min)
	}
	last := float64(levels - 1)
	if math.IsNaN(score) || math.IsInf(score, 0) || score < 0 {
		score = 0
	}
	if score > last {
		score = last
	}
	value := float64(r.Min) + score/last*float64(r.Max-r.Min)
	return r.Clamp(int(math.Round(value)))
}

// Apply writes the decision to the light. Values are set before power so the
// bulb does not briefly turn on at its old brightness and temperature.
func Apply(l light.Light, d Decision) error {
	if l == nil {
		return errors.New("mood: light is required")
	}
	switch d.Power {
	case PowerOff:
		return l.SetPower(false)
	case PowerOn, PowerLeave:
		if err := l.SetBrightness(d.Brightness); err != nil {
			return fmt.Errorf("set brightness: %w", err)
		}
		if err := l.SetTemp(d.Temp); err != nil {
			return fmt.Errorf("set temperature: %w", err)
		}
		if d.Power == PowerOn {
			if err := l.SetPower(true); err != nil {
				return fmt.Errorf("turn on: %w", err)
			}
		}
		return nil
	default:
		return fmt.Errorf("mood: unexpected power choice %q", d.Power)
	}
}

// Uncertain returns the applied lighting dimensions that Jev was not
// confident about. Activity and power are always visible in the result, so
// they are not listed here; an off decision applies no lighting values.
func (d Decision) Uncertain() []string {
	if d.Power == PowerOff {
		return nil
	}
	const threshold = 0.5
	var out []string
	if d.BrightnessConfidence < threshold {
		out = append(out, "brightness")
	}
	if d.WarmthConfidence < threshold {
		out = append(out, "temperature")
	}
	return out
}
