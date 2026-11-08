# lumen

[![Go Reference](https://pkg.go.dev/badge/github.com/lohitcode/lumen.svg)](https://pkg.go.dev/github.com/lohitcode/lumen)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

A keyboard-driven terminal UI for your smart lights — local by default, one static binary, and no account for normal control. Normal control never leaves your LAN; the optional comment mode asks TypeSafe's Jev model for a typed mood decision.

Ships with a **WiZ driver** out of the box, but the light interface is small and generic: if your lamp speaks some other protocol (Hue, TP-Link Kasa, ESPHome, MQTT, …), you can add it with one short driver and the whole UI — discovery, switching, live state, persistence — just works.

```
  LUMEN  Study Lamp

  ● ON  45% • 4900 K

  ╭──────────────────────────────────────────────────────────╮
  │                                                          │
  │  CONTROLS                                                │
  │                                                          │
  │  ›  Brightness      ████████░░░░░░░░░░░░░░░░░       45%  │
  │                                                          │
  │     Temperature     ██████████████░░░░░░░░░░░     4900 K │
  │                                                          │
  ╰──────────────────────────────────────────────────────────╯

  ● live

  ↑↓ select  ←→ adjust  o power  s lights  q quit
```

## Features

- **Automatic discovery** — finds lights on your network via broadcast; no configuration needed
- **Real names** — shows each light's friendly device name, not its IP
- **Live state** — power, brightness, and white temperature refresh every two seconds
- **Silky sliders** — custom fixed-width bars animated with frame-rate-independent smoothing at 60 fps
- **Multi-light switching** — press `s` to re-scan and jump between lights instantly
- **Inline aliases** — rename any light right in the switcher; names persist per light
- **Remembers you** — reopens the light you used last time automatically
- **Natural-language moods** — `lumen --comment` asks TypeSafe's Jev for a typed power/brightness/temperature decision; no LLM is involved
- **Driver architecture** — a small Go interface per protocol; the UI never talks to hardware directly
- **Local by default** — normal control stays on your LAN; only comment mode sends your request and current light state to TypeSafe's Jev API
- **Single binary** — pure Go, no runtime dependencies

## Requirements

- [Go](https://go.dev/dl/) 1.26+ (only to install/build)
- At least one supported light on the same network as your computer
- For the built-in WiZ driver: local communication enabled in the WiZ mobile app — **Settings → Security settings → Allow local communication** (on newer firmware, set local control to **"All controls"**)
- For comment mode only: a TypeSafe Jev API key (see [Natural-language moods](#natural-language-moods-with-jev))

## Install

```sh
go install github.com/lohitcode/lumen@latest
```

Make sure `$(go env GOPATH)/bin` is in your `PATH`.

Or build from source:

```sh
git clone https://github.com/lohitcode/lumen
cd lumen
go install .
```

## Usage

```sh
lumen                              # reopen your last light, or discover
lumen --host 192.168.1.42          # target a specific light
lumen --name "Reading Lamp"        # name a light (shown instead of its address)
lumen --host 192.168.1.42 --temp 3400 --brightness 70  # set both, turn on, and exit
lumen --comment                    # describe a mood; Jev applies it and exits
lumen comment "I'm eating dinner"  # one-shot comment, no prompt
```

Lights show their friendly device name when the driver can read one. WiZ firmware that keeps names cloud-side can be named locally instead — the `--name` label is saved per light and shown from then on.

| Key | Action |
| --- | --- |
| `o` / `space` | Toggle power |
| `↑` `↓` / `k` `j` | Select brightness or temperature |
| `←` `→` / `h` `l` | Adjust the selected value (±2% brightness, ±100 K) |
| `s` | Scan the network and switch to another light |
| `n` (in switcher) | Rename the highlighted light inline |
| `q` / `esc` / `ctrl+c` | Quit |

### Natural-language moods with Jev

`lumen --comment` (or `lumen comment`) reads one request, asks TypeSafe's
[Jev](https://typesafe.ai) System One model for a typed decision, applies it,
and exits. It is a two-step flow: run the command, press Enter, then type the
request and press Enter again.

```text
$ lumen --comment
▍ Describe the lighting you want: I'm eating dinner right now

╭──────────────────────────────────────────────────────────────╮
│                                                              │
│  LUMEN  Study Lamp                                           │
│                                                              │
│  ▍ EATING  100%                                              │
│  Sunday 9:15 PM  ·  night  ·  meal                           │
│                                                              │
│  Power       ● ON                                            │
│  Brightness  ████████░░░░░░░░  52%  was 40%                  │
│  Temperature ██████░░░░░░░░░░  4087 K  neutral  was 4000 K   │
│                                                              │
│  “I'm eating dinner right now”                               │
│                                                              │
╰──────────────────────────────────────────────────────────────╯
  jev-1.14.0
  confidence  power 62%
              brightness 73%  ·  temperature 62%

$ lumen comment "I'm studying and the light is too dark"
```

Jev answers four declared questions: activity, power (`on`, `off`, `leave`),
brightness, and warmth. It cannot return free-form prose; every answer is a
choice name or a score constrained by the schema. lumen maps the scores onto
the light's hardware ranges deterministically. There is no LLM in this path.
The local time context (timezone, day of week, and time of day) travels with
the request, so the same prompt can produce warmer, dimmer light late at night
and brighter, cooler light during the day. Comment mode cannot be combined with
`--temp` or `--brightness`. It is a
mood-level decision, not a precise numeric command; use the numeric flags when
you need exact values. When passing a one-shot request, put flags before the
text, for example `lumen comment --host 192.168.1.42 "..."`.

Only the text you type, the light's current power/brightness/temperature, its
hardware ranges, and the local time context (timezone, day of week, and time of
day) are sent to `https://api.typesafe.ai/v1/systemone`. The light's name and IP
are not sent. Everything else stays on your machine.

Credentials are read from the environment first, then from
`~/.config/lumen/jev.env`:

```sh
mkdir -p ~/.config/lumen
cat > ~/.config/lumen/jev.env <<'EOF'
JEV_API_KEY=your-key
JEV_MODEL=jev-1.14.0
JEV_BASE_URL=https://api.typesafe.ai/v1/systemone
EOF
chmod 600 ~/.config/lumen/jev.env
```

`JEV_MODEL` and `JEV_BASE_URL` are optional and default to the values above.
Environment variables (`JEV_API_KEY`, `JEV_MODEL`, `JEV_BASE_URL`, or
`TYPESAFE_API_KEY`) override the file. If Jev is unsure about an applied value,
the card marks it in amber and adds a small `~ ... uncertain` note. In a
terminal the result is the color card above; when stdout is piped it prints a
single plain line instead, so scripting stays easy. The prompt and progress
message go to stderr. A successful comment also becomes the last light, just
like opening the UI.

### Session persistence

The light you open is saved to your user config directory (`~/Library/Application Support/lumen/config.json` on macOS, `~/.config/lumen/config.json` on Linux) and reopened automatically next launch. If that light is unreachable, lumen falls back to discovery. Switching lights with `s` updates the saved choice.

## Supporting your own lights

Everything above is hardware-agnostic. A driver is two small types: a `Light` (one lamp) and a `Driver` (how to find and reconnect to lamps). See `light/light.go` for the full definitions and `wiz/` for a complete, compact implementation.

```go
type Light interface {
    Driver() string              // protocol name, e.g. "wiz"
    Address() string             // reachable address (IP, host, …)
    Label() string               // shown in pickers and the status bar
    Ranges() Ranges              // hardware limits for brightness/temperature
    State() (State, error)       // current power, brightness, temperature
    SetPower(on bool) error
    SetBrightness(percent int) error
    SetTemp(kelvin int) error
}

type Driver interface {
    Name() string
    Discover(timeout time.Duration) ([]Light, error)
    Connect(address string) (Light, error)
}
```

To add a driver:

1. Create a package (e.g. `hue/`) that implements both interfaces.
2. Register it: `func init() { light.Register(Driver{}) }`.
3. Blank-import it in `main.go` next to the WiZ driver.

That's it — discovery, the `s` switcher, last-light persistence, and the dashboard all pick it up automatically. Drivers clamp values to their own hardware ranges, so the UI needs no per-device knowledge.

## How the WiZ driver works

WiZ lights listen on UDP port 38899 for small JSON commands. The driver broadcasts `getPilot` to discover bulbs, reads state with `getPilot`, reads each bulb's friendly name with `getSystemConfig`, writes changes with `setPilot` (falling back to the legacy `setState` on older firmware), and performs the `registration` handshake before writes. Everything stays on your LAN.

## Project layout

```
main.go             entry point: flags, comment prompt, last-light reconnect, discovery picker
light/light.go      the generic Light and Driver interfaces + driver registry
config/config.go    session persistence (last light) in your user config dir
config/env.go       JEV_* loading for comment mode
internal/jev/       typed TypeSafe System One client
internal/mood/      natural-language request → typed decision → hardware values
ui/tui.go           Bubble Tea model: keys, refresh loop, light switcher
ui/view.go          Lipgloss rendering: dashboard, picker, sliders, colors
wiz/                built-in WiZ driver (client, discovery, registration, light)
```

## Troubleshooting

- **No lights found** — confirm your computer and the light are on the same network and that local control is enabled in the vendor app. Some routers isolate wireless clients from each other (AP isolation); disable it.
- **WiZ commands are rejected** — newer WiZ firmware set to "Only verified controls" blocks unsigned local commands; switch local control to "All controls" in the WiZ app.
- **Discovery is slow or flaky** — check that your firewall allows outbound UDP on your local network (the WiZ protocol uses port 38899).
- **`JEV_API_KEY is not set`** — add the key to `~/.config/lumen/jev.env` or export it. Comment mode needs outbound HTTPS to `api.typesafe.ai`; normal TUI control does not.
- **`jev: http 401`** — the key is invalid or expired. Rotate it in the TypeSafe console and update `jev.env`.
- **Comment mode cannot reach Jev** — Jev is a hosted API. Use `--temp` / `--brightness` for fully local, non-interactive control.

## Contributing

Issues and pull requests are welcome — new drivers for other protocols are especially appreciated. Keep it small, local, and dependency-light; that's the spirit of the project.

## License

[MIT](LICENSE)
