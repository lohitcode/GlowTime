package main

import (
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/lohitcode/lumen/internal/mood"
	"github.com/lohitcode/lumen/light"
)

const (
	outputContentWidth = 58
	outputMeterWidth   = 16
)

var (
	outTitle = lipgloss.Color("#FFF1C7")
	outText  = lipgloss.Color("#E8EBFA")
	outMuted = lipgloss.Color("#737C9E")
	outDim   = lipgloss.Color("#596176")
	outWarm  = lipgloss.Color("#F5D67A")
	outGreen = lipgloss.Color("#7FD962")
	outTrack = lipgloss.Color("#343B56")
)

// stdoutIsTerminal reports whether the result card should replace the plain,
// script-friendly summary. Colors are stripped automatically when piped, but
// the card itself is not useful to a parser.
func stdoutIsTerminal() bool {
	stat, err := os.Stdout.Stat()
	return err == nil && stat.Mode()&os.ModeCharDevice != 0
}

func commentPrompt() string {
	return lipgloss.NewStyle().Bold(true).Foreground(outWarm).Render("▍ ") +
		lipgloss.NewStyle().Foreground(outMuted).Render("Describe the lighting you want: ")
}

func announceAsking() {
	fmt.Fprintln(os.Stderr, lipgloss.NewStyle().Foreground(outMuted).Render("lumen: asking Jev…"))
}

// renderDecision draws the human-facing result card. Labels, the quoted
// request, and confidence metadata are deliberately muted; the activity and
// the applied values carry the color and weight.
func renderDecision(name, request string, before light.State, ranges light.Ranges, d mood.Decision, now time.Time) string {
	activity := strings.ToLower(strings.TrimSpace(d.Activity))
	if activity == "" || activity == "other" {
		activity = "mood"
	}
	accent := activityColor(activity)

	name = truncateRunes(strings.TrimSpace(name), 42)
	header := lipgloss.NewStyle().Bold(true).Foreground(outTitle).Render("LUMEN")
	if name != "" {
		header += lipgloss.NewStyle().Foreground(outMuted).Render("  " + name)
	}

	activityLine := lipgloss.NewStyle().Bold(true).Foreground(accent).Render("▍ " + strings.ToUpper(activity))
	if d.ActivityConfidence > 0 {
		activityLine += lipgloss.NewStyle().Foreground(outDim).Render(
			fmt.Sprintf("  %d%%", int(math.Round(d.ActivityConfidence*100))))
	}

	detail := lipgloss.NewStyle().Foreground(outMuted).Render(
		now.Format("Monday 3:04 PM") + "  ·  " + mood.TimeOfDay(now.Hour()) + "  ·  " + activityDetail(activity))

	content := []string{
		header,
		"",
		activityLine,
		detail,
		"",
		outputLabel("Power") + powerValue(d, before),
	}
	if d.Power != mood.PowerOff {
		content = append(content,
			outputLabel("Brightness")+brightnessValue(d, before, ranges),
			outputLabel("Temperature")+temperatureValue(d, before, ranges),
		)
	}
	content = append(content, "", lipgloss.NewStyle().Foreground(outDim).Italic(true).Render(
		"“"+truncateRunes(strings.Join(strings.Fields(request), " "), 53)+"”"))

	for i := range content {
		content[i] = lipgloss.NewStyle().Width(outputContentWidth).Render(content[i])
	}

	card := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(accent).
		Padding(1, 2).
		Width(outputContentWidth + 4).
		Render(strings.Join(content, "\n"))

	return "\n" + card + "\n" + renderFooter(d) + "\n"
}

func plainDecision(name string, before light.State, d mood.Decision) string {
	if d.Power == mood.PowerOff {
		return fmt.Sprintf("%s: off", name)
	}
	suffix := ""
	if d.Power == mood.PowerLeave && !before.On {
		suffix = " (power unchanged, light is off)"
	}
	return fmt.Sprintf("%s: %d%% brightness, %d K%s", name, d.Brightness, d.Temp, suffix)
}

func outputLabel(text string) string {
	return lipgloss.NewStyle().Foreground(outMuted).Width(12).Render(text)
}

func powerValue(d mood.Decision, before light.State) string {
	green := lipgloss.NewStyle().Foreground(outGreen).Bold(true)
	muted := lipgloss.NewStyle().Foreground(outMuted)
	off := lipgloss.NewStyle().Foreground(outDim).Bold(true)
	switch d.Power {
	case mood.PowerOff:
		suffix := ""
		if before.On {
			suffix = "  turned off"
		}
		return off.Render("● OFF") + muted.Render(suffix)
	case mood.PowerLeave:
		if before.On {
			return green.Render("● ON") + muted.Render("  unchanged")
		}
		return off.Render("● OFF") + muted.Render("  unchanged")
	default:
		suffix := ""
		if !before.On {
			suffix = "  turned on"
		}
		return green.Render("● ON") + muted.Render(suffix)
	}
}

func brightnessValue(d mood.Decision, before light.State, ranges light.Ranges) string {
	value := lipgloss.NewStyle().Foreground(outText).Bold(true).Render(fmt.Sprintf("%d%%", d.Brightness))
	row := renderMeter(d.Brightness, ranges.Brightness, outputMeterWidth, outWarm) + "  " + value
	if before.On && before.Brightness > 0 && before.Brightness != d.Brightness {
		row += lipgloss.NewStyle().Foreground(outDim).Render(fmt.Sprintf("  was %d%%", before.Brightness))
	}
	return row
}

func temperatureValue(d mood.Decision, before light.State, ranges light.Ranges) string {
	color := tempColor(d.Temp, ranges.Temp)
	value := lipgloss.NewStyle().Foreground(outText).Bold(true).Render(fmt.Sprintf("%d K", d.Temp))
	label := lipgloss.NewStyle().Foreground(color).Render(tempLabel(d.Temp, ranges.Temp))
	row := renderMeter(d.Temp, ranges.Temp, outputMeterWidth, color) + "  " + value + "  " + label
	if before.On && before.Temp > 0 && before.Temp != d.Temp {
		row += lipgloss.NewStyle().Foreground(outDim).Render(fmt.Sprintf("  was %d K", before.Temp))
	}
	return row
}

func renderMeter(value int, r light.Range, width int, fill lipgloss.Color) string {
	p := 0.0
	if r.Max > r.Min {
		p = float64(value-r.Min) / float64(r.Max-r.Min)
	}
	if p < 0 {
		p = 0
	}
	if p > 1 {
		p = 1
	}
	filled := int(math.Round(p * float64(width)))
	return lipgloss.NewStyle().Foreground(fill).Render(strings.Repeat("█", filled)) +
		lipgloss.NewStyle().Foreground(outTrack).Render(strings.Repeat("░", width-filled))
}

func renderFooter(d mood.Decision) string {
	model := d.Model
	if model == "" {
		model = "Jev"
	}
	muted := lipgloss.NewStyle().Foreground(outMuted)
	sep := muted.Render("  ·  ")
	lines := []string{
		"  " + muted.Render(model),
		"  " + muted.Render("confidence  ") + confidenceValue("power", d.PowerConfidence),
	}
	if d.Power != mood.PowerOff {
		lines = append(lines, "  "+muted.Render("            ")+
			confidenceValue("brightness", d.BrightnessConfidence)+
			sep+confidenceValue("temperature", d.WarmthConfidence))
	}
	if uncertain := d.Uncertain(); len(uncertain) > 0 {
		lines = append(lines, "  "+lipgloss.NewStyle().Foreground(outWarm).Render(
			"~ "+strings.Join(uncertain, " and ")+" uncertain"))
	}
	return strings.Join(lines, "\n")
}

func confidenceValue(name string, confidence float64) string {
	color := outGreen
	if confidence < 0.5 {
		color = outWarm
	}
	return lipgloss.NewStyle().Foreground(outMuted).Render(name+" ") +
		lipgloss.NewStyle().Foreground(color).Bold(true).Render(
			fmt.Sprintf("%d%%", int(math.Round(confidence*100))))
}

func activityColor(activity string) lipgloss.Color {
	switch activity {
	case "focus":
		return lipgloss.Color("#8BD5FF")
	case "reading":
		return lipgloss.Color("#F5D67A")
	case "eating":
		return lipgloss.Color("#FFB27A")
	case "relaxing":
		return lipgloss.Color("#C7A9FF")
	case "sleep":
		return lipgloss.Color("#8A93E8")
	case "movie":
		return lipgloss.Color("#E89BFF")
	case "morning":
		return lipgloss.Color("#FFE07A")
	default:
		return lipgloss.Color("#9EA8C8")
	}
}

func activityDetail(activity string) string {
	switch activity {
	case "focus":
		return "deep work"
	case "reading":
		return "soft reading light"
	case "eating":
		return "meal"
	case "relaxing":
		return "wind-down"
	case "sleep":
		return "lights out"
	case "movie":
		return "screen time"
	case "morning":
		return "start the day"
	default:
		return "custom mood"
	}
}

func tempColor(temp int, r light.Range) lipgloss.Color {
	p := 0.0
	if r.Max > r.Min {
		p = float64(temp-r.Min) / float64(r.Max-r.Min)
	}
	if p < 0 {
		p = 0
	}
	if p > 1 {
		p = 1
	}
	red := int(255 - p*110)
	green := int(172 + p*46)
	blue := int(90 + p*160)
	return lipgloss.Color(fmt.Sprintf("#%02X%02X%02X", red, green, blue))
}

func tempLabel(temp int, r light.Range) string {
	p := 0.0
	if r.Max > r.Min {
		p = float64(temp-r.Min) / float64(r.Max-r.Min)
	}
	switch {
	case p < 0.1:
		return "amber"
	case p < 0.35:
		return "warm"
	case p < 0.6:
		return "neutral"
	case p < 0.85:
		return "cool"
	default:
		return "daylight"
	}
}

func truncateRunes(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	if limit < 2 {
		return string(runes[:limit])
	}
	return string(runes[:limit-1]) + "…"
}
