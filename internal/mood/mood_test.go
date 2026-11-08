package mood

import (
	"context"
	"errors"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/lohitcode/lumen/internal/jev"
	"github.com/lohitcode/lumen/light"
)

type fakeClient struct {
	state     any
	questions map[string]jev.Question
	resp      jev.Response
	err       error
}

func (f *fakeClient) Ask(_ context.Context, state any, questions map[string]jev.Question) (jev.Response, error) {
	f.state = state
	f.questions = questions
	return f.resp, f.err
}

type fakeLight struct {
	ranges light.Ranges
	calls  []string
}

func (f *fakeLight) Driver() string       { return "fake" }
func (f *fakeLight) Address() string      { return "127.0.0.1" }
func (f *fakeLight) Label() string        { return "Fake" }
func (f *fakeLight) Ranges() light.Ranges { return f.ranges }
func (f *fakeLight) State() (light.State, error) {
	return light.State{On: true, Brightness: 40, Temp: 4000}, nil
}
func (f *fakeLight) SetPower(on bool) error {
	f.calls = append(f.calls, fmt.Sprintf("power:%t", on))
	return nil
}
func (f *fakeLight) SetBrightness(percent int) error {
	f.calls = append(f.calls, fmt.Sprintf("brightness:%d", percent))
	return nil
}
func (f *fakeLight) SetTemp(kelvin int) error {
	f.calls = append(f.calls, fmt.Sprintf("temp:%d", kelvin))
	return nil
}

func testRanges() light.Ranges {
	return light.Ranges{
		Brightness: light.Range{Min: 1, Max: 100},
		Temp:       light.Range{Min: 2700, Max: 6500},
	}
}

func TestAskMapsTypedAnswersToHardwareValues(t *testing.T) {
	c := &fakeClient{resp: jev.Response{
		Model: "jev-test",
		Answers: map[string]jev.Answer{
			"power":      {Type: "choice", Choice: "on", Confidence: 1.0},
			"activity":   {Type: "choice", Choice: "focus", Confidence: 1.0},
			"brightness": {Type: "score", Score: 2.96, Confidence: 0.89},
			"warmth":     {Type: "score", Score: 2.35, Confidence: 0.79},
		},
	}}

	now := time.Date(2026, 11, 8, 21, 0, 0, 0, time.FixedZone("IST", 5*3600+1800))
	d, err := Ask(context.Background(), c, "  I am studying and the light is too dark.  ", light.State{
		On: true, Brightness: 30, Temp: 4000,
	}, testRanges(), now)
	if err != nil {
		t.Fatal(err)
	}

	if d.Power != PowerOn || d.Activity != "focus" {
		t.Fatalf("decision = %+v", d)
	}
	if d.Model != "jev-test" {
		t.Errorf("model = %q", d.Model)
	}
	if want := 74; d.Brightness != want {
		t.Errorf("brightness = %d, want %d", d.Brightness, want)
	}
	if want := 4933; d.Temp != want {
		t.Errorf("temp = %d, want %d", d.Temp, want)
	}
	if d.BrightnessConfidence != 0.89 || d.WarmthConfidence != 0.79 {
		t.Errorf("confidences = %+v", d)
	}

	state, ok := c.state.(map[string]any)
	if !ok {
		t.Fatalf("state type = %T", c.state)
	}
	if state["request"] != "I am studying and the light is too dark." {
		t.Errorf("request = %v", state["request"])
	}
	if state["local_time"] != now.Format(time.RFC3339) {
		t.Errorf("local_time = %v", state["local_time"])
	}
	if state["day_of_week"] != "Sunday" {
		t.Errorf("day_of_week = %v", state["day_of_week"])
	}
	if state["time_of_day"] != "night" {
		t.Errorf("time_of_day = %v", state["time_of_day"])
	}
	if state["timezone"] != "IST" {
		t.Errorf("timezone = %v", state["timezone"])
	}
	current, ok := state["current"].(map[string]any)
	if !ok || current["brightness_percent"] != 30 || current["on"] != true {
		t.Errorf("current = %#v", state["current"])
	}

	for _, key := range []string{"power", "activity", "brightness", "warmth"} {
		if _, ok := c.questions[key]; !ok {
			t.Errorf("missing question %q", key)
		}
	}
	if got := c.questions["power"].Type; got != "choice" {
		t.Errorf("power type = %q", got)
	}
	if got, ok := c.questions["brightness"].Criteria.([]string); !ok || len(got) != 5 {
		t.Errorf("brightness criteria = %#v", c.questions["brightness"].Criteria)
	}
}

func TestTimeOfDay(t *testing.T) {
	tests := map[int]string{
		0: "late night", 4: "late night",
		5: "early morning", 8: "early morning",
		9: "morning", 11: "morning",
		12: "afternoon", 16: "afternoon",
		17: "evening", 20: "evening",
		21: "night", 23: "night",
	}
	for hour, want := range tests {
		if got := TimeOfDay(hour); got != want {
			t.Errorf("TimeOfDay(%d) = %q, want %q", hour, got, want)
		}
	}
}

func TestScoreValueClampsToHardwareRange(t *testing.T) {
	r := light.Range{Min: 2700, Max: 6500}
	if got := scoreValue(-3, 5, r); got != 2700 {
		t.Errorf("low score = %d, want 2700", got)
	}
	if got := scoreValue(9, 5, r); got != 6500 {
		t.Errorf("high score = %d, want 6500", got)
	}
	if got := scoreValue(2, 5, r); got != 4600 {
		t.Errorf("mid score = %d, want 4600", got)
	}
}

func TestAskPowerOffDoesNotRequireLightingScores(t *testing.T) {
	c := &fakeClient{resp: jev.Response{Answers: map[string]jev.Answer{
		"power":    {Type: "choice", Choice: "off", Confidence: 1.0},
		"activity": {Type: "choice", Choice: "sleep", Confidence: 1.0},
	}}}
	d, err := Ask(context.Background(), c, "I am going to sleep, turn the light off.",
		light.State{On: true, Brightness: 50, Temp: 3000}, testRanges(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if d.Power != PowerOff || d.Activity != "sleep" {
		t.Fatalf("decision = %+v", d)
	}
	if got := d.Uncertain(); len(got) != 0 {
		t.Errorf("off decision uncertain dimensions = %v", got)
	}
}

func TestAskRejectsMissingOrMalformedAnswers(t *testing.T) {
	base := map[string]jev.Answer{
		"power":      {Type: "choice", Choice: "on", Confidence: 1.0},
		"activity":   {Type: "choice", Choice: "focus", Confidence: 1.0},
		"brightness": {Type: "score", Score: 2, Confidence: 0.8},
		"warmth":     {Type: "score", Score: 2, Confidence: 0.8},
	}
	tests := map[string]struct {
		answers map[string]jev.Answer
		request string
	}{
		"missing power":      {answers: map[string]jev.Answer{"brightness": base["brightness"], "warmth": base["warmth"]}, request: "dim"},
		"invalid power":      {answers: map[string]jev.Answer{"power": {Type: "choice", Choice: "dim"}, "brightness": base["brightness"], "warmth": base["warmth"]}, request: "dim"},
		"missing brightness": {answers: map[string]jev.Answer{"power": base["power"], "warmth": base["warmth"]}, request: "dim"},
		"wrong brightness type": {answers: map[string]jev.Answer{
			"power": base["power"], "brightness": {Type: "choice", Choice: "bright"}, "warmth": base["warmth"],
		}, request: "dim"},
		"empty request": {answers: base, request: "   "},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			c := &fakeClient{resp: jev.Response{Answers: tc.answers}}
			if _, err := Ask(context.Background(), c, tc.request, light.State{}, testRanges(), time.Now()); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestAskPropagatesClientError(t *testing.T) {
	c := &fakeClient{err: errors.New("network down")}
	if _, err := Ask(context.Background(), c, "study", light.State{}, testRanges(), time.Now()); !errors.Is(err, c.err) {
		t.Fatalf("err = %v", err)
	}
}

func TestApplyOrdersValuesBeforePower(t *testing.T) {
	l := &fakeLight{ranges: testRanges()}
	d := Decision{Power: PowerOn, Brightness: 74, Temp: 4933}
	if err := Apply(l, d); err != nil {
		t.Fatal(err)
	}
	want := []string{"brightness:74", "temp:4933", "power:true"}
	if fmt.Sprint(l.calls) != fmt.Sprint(want) {
		t.Fatalf("calls = %v, want %v", l.calls, want)
	}
}

func TestApplyOffLeavesLightingUntouched(t *testing.T) {
	l := &fakeLight{ranges: testRanges()}
	if err := Apply(l, Decision{Power: PowerOff, Brightness: 74, Temp: 4933}); err != nil {
		t.Fatal(err)
	}
	want := []string{"power:false"}
	if fmt.Sprint(l.calls) != fmt.Sprint(want) {
		t.Fatalf("calls = %v, want %v", l.calls, want)
	}
}

func TestApplyLeaveDoesNotChangePower(t *testing.T) {
	l := &fakeLight{ranges: testRanges()}
	if err := Apply(l, Decision{Power: PowerLeave, Brightness: 74, Temp: 4933}); err != nil {
		t.Fatal(err)
	}
	want := []string{"brightness:74", "temp:4933"}
	if fmt.Sprint(l.calls) != fmt.Sprint(want) {
		t.Fatalf("calls = %v, want %v", l.calls, want)
	}
}

func TestApplyRejectsUnknownPower(t *testing.T) {
	l := &fakeLight{ranges: testRanges()}
	if err := Apply(l, Decision{Power: "dim"}); err == nil {
		t.Fatal("expected an error")
	}
	if len(l.calls) != 0 {
		t.Fatalf("calls = %v, want none", l.calls)
	}
}

func TestUncertainUsesOnlyAppliedAnswers(t *testing.T) {
	confident := Decision{
		Power: PowerOn, PowerConfidence: 0.9,
		BrightnessConfidence: 0.9, WarmthConfidence: 0.9,
	}
	if got := confident.Uncertain(); len(got) != 0 {
		t.Errorf("confident decision uncertain dimensions = %v", got)
	}
	weak := confident
	weak.WarmthConfidence = 0.2
	if got := weak.Uncertain(); len(got) != 1 || got[0] != "temperature" {
		t.Errorf("weak warmth uncertainty = %v", got)
	}
	off := Decision{Power: PowerOff, PowerConfidence: 0.9, WarmthConfidence: 0.0}
	if got := off.Uncertain(); len(got) != 0 {
		t.Errorf("unused warmth confidence flagged for off decision: %v", got)
	}
}

func TestScoreValueIsFinite(t *testing.T) {
	r := light.Range{Min: 0, Max: 100}
	if got := scoreValue(math.NaN(), 5, r); got < 0 || got > 100 {
		t.Fatalf("NaN score produced %d", got)
	}
}
