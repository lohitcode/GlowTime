// Command lumen is a terminal UI for controlling smart lights on the
// local network without going through any cloud. It ships with a WiZ driver;
// other lights can be added by implementing the light.Light interface.
//
// Comment mode (lumen --comment or lumen comment) asks TypeSafe's Jev model
// for a typed lighting decision and applies it without opening the UI.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/lohitcode/lumen/config"
	"github.com/lohitcode/lumen/internal/jev"
	"github.com/lohitcode/lumen/internal/mood"
	"github.com/lohitcode/lumen/light"
	"github.com/lohitcode/lumen/ui"

	// Built-in drivers. Add new ones here.
	_ "github.com/lohitcode/lumen/wiz"
)

const (
	discoverTimeout = 2 * time.Second
	jevTimeout      = 45 * time.Second
)

func main() {
	host := flag.String("host", "", "light address; discovers lights when omitted")
	driverName := flag.String("driver", "wiz", "driver used with --host")
	name := flag.String("name", "", "display name for the light; stored locally and on WiZ bulbs that accept names")
	comment := flag.Bool("comment", false, "read a natural-language lighting request, ask Jev, apply it, and exit")
	temp := flag.Int("temp", 0, "set white temperature in kelvin, turn the light on, and exit without opening the UI")
	brightness := flag.Int("brightness", 0, "set brightness percent, turn the light on, and exit without opening the UI")

	flag.Usage = usage
	args := os.Args[1:]
	commentCommand := false
	if len(args) > 0 && args[0] == "comment" {
		commentCommand = true
		args = args[1:]
	}
	// flag.CommandLine is ExitOnError, so Parse does not return on failure.
	_ = flag.CommandLine.Parse(args)
	if commentCommand {
		*comment = true
	}
	request := strings.TrimSpace(strings.Join(flag.Args(), " "))

	if *comment && (*temp != 0 || *brightness != 0) {
		fatal(errors.New("--comment cannot be combined with --temp or --brightness"))
	}

	var jevClient *jev.Client
	if *comment {
		cfg, err := jevConfig()
		if err != nil {
			fatal(err)
		}
		jevClient, err = jev.NewClient(cfg)
		if err != nil {
			fatal(err)
		}
	}

	labels := config.LoadNames()
	selected, err := selectLight(*host, *driverName, labels)
	if err != nil {
		fatal(err)
	}

	if *name != "" {
		labels[config.NamesKey(selected.Driver(), selected.Address())] = *name
		if setter, ok := selected.(interface{ SetName(string) error }); ok {
			if err := setter.SetName(*name); err != nil {
				// Firmware that rejects local names is fine; the label still
				// applies in the UI and persists in the config file.
				fmt.Fprintln(os.Stderr, "lumen: device kept its current name:", err)
			}
		}
		if err := config.SaveName(selected.Driver(), selected.Address(), *name); err != nil {
			fmt.Fprintln(os.Stderr, "lumen: could not save name:", err)
		}
	}

	if *comment {
		if request == "" {
			request, err = readCommentPrompt()
			if err != nil {
				fatal(err)
			}
		}
		if err := applyComment(selected, request, jevClient, labels); err != nil {
			fatal(err)
		}
		return
	}

	if *temp != 0 || *brightness != 0 {
		if *brightness != 0 {
			if err := selected.SetBrightness(*brightness); err != nil {
				fatal(err)
			}
		}
		if *temp != 0 {
			if err := selected.SetTemp(*temp); err != nil {
				fatal(err)
			}
		}
		if err := selected.SetPower(true); err != nil {
			fatal(err)
		}
		// Read back so the printed values reflect driver clamping.
		if state, err := selected.State(); err == nil {
			fmt.Printf("%s: %d K, %d%% brightness\n", displayName(selected, labels), state.Temp, state.Brightness)
		}
		return
	}

	if err := config.SaveLast(config.LastLight{
		Driver:  selected.Driver(),
		Address: selected.Address(),
	}); err != nil {
		fmt.Fprintln(os.Stderr, "lumen: could not save last light:", err)
	}
	if err := ui.Run(selected, labels, ui.Hooks{
		OnSwitch: func(l light.Light) {
			_ = config.SaveLast(config.LastLight{Driver: l.Driver(), Address: l.Address()})
		},
		OnRename: func(l light.Light, name string) {
			_ = config.SaveName(l.Driver(), l.Address(), name)
		},
	}); err != nil {
		fatal(err)
	}
}

func usage() {
	out := flag.CommandLine.Output()
	fmt.Fprintln(out, "Usage:")
	fmt.Fprintln(out, "  lumen [flags]")
	fmt.Fprintln(out, "  lumen comment [flags] [request]")
	fmt.Fprintln(out, "  lumen --comment [flags] [request]")
	fmt.Fprintln(out)
	flag.PrintDefaults()
}

// jevConfig loads credentials from the environment first, then from the
// per-user jev.env file. This keeps the key out of shell history and out of
// the repository.
func jevConfig() (jev.Config, error) {
	path := config.JevEnvPath()
	fileValues, err := config.LoadEnvFile(path)
	if err != nil {
		return jev.Config{}, fmt.Errorf("read %s: %w", path, err)
	}
	value := func(envKey, fileKey string) string {
		if v := strings.TrimSpace(os.Getenv(envKey)); v != "" {
			return v
		}
		return strings.TrimSpace(fileValues[fileKey])
	}

	key := value("JEV_API_KEY", "JEV_API_KEY")
	if key == "" {
		key = value("TYPESAFE_API_KEY", "TYPESAFE_API_KEY")
	}
	if key == "" {
		return jev.Config{}, fmt.Errorf("JEV_API_KEY is not set; add it to %s or export it", path)
	}
	return jev.Config{
		BaseURL: value("JEV_BASE_URL", "JEV_BASE_URL"),
		APIKey:  key,
		Model:   value("JEV_MODEL", "JEV_MODEL"),
		Timeout: jevTimeout,
	}, nil
}

// applyComment reads the light's current state, asks Jev for a typed decision,
// applies it, and prints the result without opening the full-screen UI.
func applyComment(l light.Light, request string, c *jev.Client, labels map[string]string) error {
	name := displayName(l, labels)
	state, err := l.State()
	if err != nil {
		return fmt.Errorf("read %s: %w", name, err)
	}

	ranges := l.Ranges()
	now := time.Now()
	announceAsking()
	ctx, cancel := context.WithTimeout(context.Background(), jevTimeout)
	defer cancel()
	decision, err := mood.Ask(ctx, c, request, state, ranges, now)
	if err != nil {
		return err
	}
	if err := mood.Apply(l, decision); err != nil {
		return err
	}
	if err := config.SaveLast(config.LastLight{Driver: l.Driver(), Address: l.Address()}); err != nil {
		fmt.Fprintln(os.Stderr, "lumen: could not save last light:", err)
	}

	if stdoutIsTerminal() {
		fmt.Print(renderDecision(name, request, state, ranges, decision, now))
	} else {
		fmt.Println(plainDecision(name, state, decision))
	}
	return nil
}

// readCommentPrompt reads one request from a terminal, or all of stdin when it
// is piped. The prompt goes to stderr so stdout stays script-friendly.
func readCommentPrompt() (string, error) {
	stat, err := os.Stdin.Stat()
	interactive := err == nil && stat.Mode()&os.ModeCharDevice != 0
	if !interactive {
		data, err := io.ReadAll(io.LimitReader(os.Stdin, 8<<10))
		if err != nil {
			return "", err
		}
		text := strings.TrimSpace(string(data))
		if text == "" {
			return "", errors.New("no lighting request was provided")
		}
		return text, nil
	}

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Fprint(os.Stderr, commentPrompt())
		line, err := reader.ReadString('\n')
		if err != nil && len(line) == 0 {
			if errors.Is(err, io.EOF) {
				return "", errors.New("no lighting request was provided")
			}
			return "", err
		}
		if text := strings.TrimSpace(line); text != "" {
			return text, nil
		}
		fmt.Fprintln(os.Stderr, "Please enter a request, or press ctrl+c to cancel.")
	}
}

// selectLight picks the light to open: an explicit address, the light saved
// from the previous session, or discovery.
func selectLight(host, driverName string, labels map[string]string) (light.Light, error) {
	if host != "" {
		d, err := light.Lookup(driverName)
		if err != nil {
			return nil, err
		}
		return d.Connect(host)
	}

	if last, ok := config.LoadLast(); ok {
		if d, err := light.Lookup(last.Driver); err == nil {
			if l, err := d.Connect(last.Address); err == nil {
				return l, nil
			}
		}
		fmt.Fprintln(os.Stderr, "lumen: last light", last.Address, "is not reachable, discovering…")
	}

	found, err := light.DiscoverAll(discoverTimeout)
	if err != nil {
		return nil, err
	}
	if len(found) == 1 {
		return found[0], nil
	}

	for i, l := range found {
		fmt.Printf("%d. %s\n", i+1, displayName(l, labels))
	}
	choice, err := askNumber("Choose a light", 1, len(found))
	if err != nil {
		return nil, err
	}
	return found[choice-1], nil
}

// displayName prefers the user's local alias over the driver's label.
func displayName(l light.Light, labels map[string]string) string {
	if alias, ok := labels[config.NamesKey(l.Driver(), l.Address())]; ok && alias != "" {
		return alias
	}
	return l.Label()
}

func askNumber(label string, min, max int) (int, error) {
	fmt.Printf("%s: ", label)
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		return 0, err
	}
	value, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil || value < min || value > max {
		return 0, errors.New("out of range")
	}
	return value, nil
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "lumen:", err)
	os.Exit(1)
}
