<div align="center">

# lumen

**Natural language in. Typed decisions out. Local light control.**

[![Go Reference](https://pkg.go.dev/badge/github.com/lohitcode/lumen.svg)](https://pkg.go.dev/github.com/lohitcode/lumen)
![Go 1.26+](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)
![License MIT](https://img.shields.io/badge/license-MIT-yellow)
![Local first](https://img.shields.io/badge/local--first-7FD962)
![Brain Jev](https://img.shields.io/badge/brain-Jev%20%2F%20TypeSafe-8BD5FF)

A terminal smart-light console for humans and agents: a local Go control layer,
a typed Jev brain for intent, and a WiZ driver that never leaves your LAN.

</div>

---

## At a glance

| Area | Detail |
|---|---|
| **Brain** | TypeSafe Jev / System One — typed decisions, no prose |
| **Control** | One Go binary: TUI, comment mode, exact flags, driver registry |
| **Device** | WiZ over local UDP `:38899`; more drivers next |
| **AI-native** | Natural language is a first-class input; hardware control stays deterministic |
| **Output** | Color card in a terminal; plain one-line summary when piped |
| **Privacy** | Local by default; only comment mode talks to the brain |
| **Status** | Early, WiZ-first, local-first |
| **License** | MIT |

> **AI at the edge of intent. Deterministic code at the edge of hardware.**

> **Requirements:** Go 1.26+ to build · a WiZ bulb on the same LAN · a Jev key only for comment mode.

---

## Two ways to drive

| TUI | Comment mode |
|---|---|
| `lumen` | `lumen --comment` |
| Live sliders, 2 s state refresh, light switcher, inline aliases | Type a mood, Jev turns it into a typed decision, lumen applies it |
| Best for hands-on control | Best for “I’m eating”, “too dark”, “going to sleep” |
| Fully local | Sends intent + light context to Jev |

### Comment mode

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
```

The mood is the bright headline. Labels, the quoted request, previous values,
and the confidence footer are muted. Brightness and temperature have their own
meters; power is green when on and dim when off.

### TUI

```text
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

| Key | Action |
|---|---|
| `o` / `space` | Toggle power |
| `↑` `↓` / `k` `j` | Select brightness or temperature |
| `←` `→` / `h` `l` | Adjust (±2% brightness, ±100 K) |
| `s` | Rescan and switch lights |
| `n` (in switcher) | Rename the highlighted light inline |
| `q` / `esc` / `ctrl+c` | Quit |

The last light and per-light aliases are stored in the user config directory.
The next `lumen` reopens that light automatically and falls back to discovery
if it is unreachable.

---

## Feature grid

| Feature | What it does |
|---|---|
| **Automatic discovery** | Broadcasts `getPilot` on the LAN; no configuration |
| **Real names** | Reads the WiZ friendly name; local aliases override it |
| **Live state** | Power, brightness, and white temperature refresh every 2 s |
| **Smooth sliders** | Frame-rate-independent 60 fps animation with fixed-width layout |
| **Multi-light** | Press `s` to rescan and switch instantly |
| **Inline aliases** | Rename in the switcher; names persist per light |
| **Remembers you** | Reopens the last light on the next launch |
| **Natural language** | Jev-powered mood mode with a typed result card |
| **Driver architecture** | One small interface per protocol; no per-device UI logic |
| **Local by default** | No cloud contact unless you use comment mode |

---

## Architecture

```text
┌──────────────────────────────────────────────────────────────────────┐
│ 1  INTENT      prompt · exact flags · TUI keys · agent skill         │
├──────────────────────────────────────────────────────────────────────┤
│ 2  BRAIN       Jev / TypeSafe System One   (hosted, typed answers)   │
│                activity · power · brightness · warmth                │
├──────────────────────────────────────────────────────────────────────┤
│ 3  JEV         internal/jev  ·  internal/mood                        │
│                typed HTTP client · schema · deterministic mapping    │
├──────────────────────────────────────────────────────────────────────┤
│ 4  CONTROL     light · wiz · config · ui · main · output             │
│                registry · clamping · persistence · card / TUI        │
├──────────────────────────────────────────────────────────────────────┤
│ 5  DEVICE      WiZ UDP :38899                                        │
│                future: Hue · Kasa · ESPHome · MQTT                   │
└──────────────────────────────────────────────────────────────────────┘
```

```mermaid
flowchart TB
    subgraph intentLayer["1 · Intent"]
        NL["natural language<br/>lumen --comment"]
        EXACT["exact control<br/>--temp / --brightness"]
        KEYS["TUI keys<br/>switcher · rename"]
    end

    subgraph brainLayer["2 · Brain — hosted"]
        JEV["Jev / TypeSafe<br/>System One"]
    end

    subgraph jevLayer["3 · Jev layer — local Go"]
        SCHEMA["typed schema<br/>+ deterministic map"]
    end

    subgraph controlLayer["4 · Control — local Go"]
        REG["driver registry"]
        CONF["config<br/>last light · aliases"]
        OUT["output<br/>card / plain line"]
    end

    subgraph deviceLayer["5 · Device — LAN"]
        WIZ["WiZ UDP :38899"]
        FUT["future drivers"]
    end

    NL --> SCHEMA
    EXACT --> REG
    KEYS --> REG
    SCHEMA -->|state + questions| JEV
    JEV -->|choice / score| SCHEMA
    SCHEMA --> REG
    CONF --> REG
    REG --> WIZ
    REG --> FUT
    REG --> OUT
```

Only the brain is remote. Intent capture, schema mapping, clamping, drivers,
config, TUI, and output all run locally.

---

## Request lifecycle — comment mode

Exact `--temp` / `--brightness` calls bypass the brain and go straight to the
control layer. The sequence below is the natural-language path.

```mermaid
sequenceDiagram
    autonumber
    actor U as You / agent
    participant C as lumen control
    participant W as WiZ bulb
    participant J as Jev brain

    U->>C: lumen --comment
    C->>W: getPilot
    W-->>C: power · brightness · temperature
    C-->>U: prompt
    U->>C: intent text
    C->>J: intent + state + ranges + time
    J-->>C: typed answers (choice / score)
    C->>C: clamp + map to hardware
    C->>W: registration + setPilot
    W-->>C: success
    C-->>U: card (TTY) or plain line (pipe)
```

### 1 · Intent

The user (or agent) provides one of:

- `lumen --comment` → prompt, then free text
- `lumen comment "..."` → one-shot text
- `lumen --temp 3400 --brightness 70` → exact values, no brain
- TUI keys → live, local control

### 2 · Brain — Jev / TypeSafe

Jev receives the request plus structured context and answers four questions.
It cannot write prose, call tools, or emit a WiZ command.

| Question | Jev type | Allowed answer | Applied to |
|---|---|---|---|
| `activity` | `choice` | focus · reading · eating · relaxing · sleep · movie · morning · other | card headline |
| `power` | `choice` | on · off · leave | `SetPower` |
| `brightness` | `score` 0–4 | e.g. `2.96` | linear map → driver brightness range |
| `warmth` | `score` 0–4 | e.g. `2.35` | linear map → driver temperature range |

Scores may be fractional. The Jev layer clamps the result to the driver’s
hardware ranges. Default model: `jev-1.14.0`; override with `JEV_MODEL`.

### 3 · Jev layer

| File | Responsibility |
|---|---|
| `internal/jev` | Small typed HTTP client: retries, timeout, Bearer auth, response decoding |
| `internal/mood` | Builds the four questions, validates answer types, maps scores to values, applies power semantics |

The request sent to Jev looks like this (abridged):

```json
{
  "model": "jev-1.14.0",
  "state": {
    "request": "I'm studying and the light is too dark",
    "local_time": "2026-11-08T21:15:00+05:30",
    "day_of_week": "Sunday",
    "time_of_day": "night",
    "timezone": "IST",
    "current": { "on": true, "brightness_percent": 30, "temp_k": 4000 },
    "hardware_ranges": { "brightness_percent": [1, 100], "temp_k": [2700, 6500] }
  },
  "questions": {
    "power": { "type": "choice", "criteria": { "on": "turn on", "off": "turn off", "leave": "unchanged" } },
    "activity": { "type": "choice", "criteria": { "focus": "deep work", "sleep": "sleep", "other": "custom" } },
    "brightness": { "type": "score", "criteria": ["very dim", "dim", "comfortable", "bright", "maximum"] },
    "warmth": { "type": "score", "criteria": ["very warm", "warm", "neutral", "cool", "daylight"] }
  }
}
```

The reply is always typed:

```json
{
  "model": "jev-1.14.0",
  "answers": {
    "power": { "type": "choice", "choice": "on", "confidence": 1.0 },
    "activity": { "type": "choice", "choice": "focus", "confidence": 1.0 },
    "brightness": { "type": "score", "score": 2.96, "confidence": 0.89 },
    "warmth": { "type": "score", "score": 2.35, "confidence": 0.63 }
  }
}
```

### 4 · Control layer

| Responsibility | Where |
|---|---|
| Driver registry + `Light` / `Driver` interfaces | `light/` |
| WiZ discovery, state, writes, registration | `wiz/` |
| Last light + aliases | `config/config.go` |
| Jev credential loading | `config/env.go` |
| TUI, switcher, sliders | `ui/` |
| Comment result card / plain output | `output.go` |

Control is deliberately deterministic: the model chooses an activity, a power
state, and two scores; Go does the arithmetic and calls the driver.

### 5 · Device layer

| Operation | WiZ call | Notes |
|---|---|---|
| Discover | broadcast `getPilot` | UDP `:38899`, dedupe by IP |
| Read state | `getPilot` | power, dimming, white temperature |
| Read name | `getSystemConfig` | friendly name, falls back to address |
| Handshake | `registration` | required before writes |
| Write | `setPilot` | falls back to legacy `setState` |

---

## Tools

| Tool | Layer | Role |
|---|---|---|
| **Go 1.26** | Control | One Go binary; `net/http`, UDP, TUI |
| **Jev / TypeSafe System One** | Brain | Typed activity/power/brightness/warmth decisions |
| **WiZ UDP JSON** | Device | Local discovery and control on `:38899` |
| **Bubble Tea** | UI | TUI event loop, refresh, switcher |
| **Lip Gloss** | Output | Colors, borders, meters, result card |
| **Bubbles textinput** | UI | Inline light renaming |
| **`net/http` + `httptest`** | Jev | Small client with no SDK dependency; fake-server tests |
| **Go test / vet / race / gofmt** | Quality | Repeatable local gates |
| **OpenCode skill** | Agents | [`.opencode/skills/lumen/SKILL.md`](.opencode/skills/lumen/SKILL.md) playbook |

---

## Quick start

### 1 · Install

```sh
go install github.com/lohitcode/lumen@latest
```

Or from source:

```sh
git clone https://github.com/lohitcode/lumen
cd lumen
go install .
```

Make sure `$(go env GOPATH)/bin` is in `PATH`.

### 2 · Point at a light

```sh
lumen                              # last light or discovery
lumen --host 192.168.1.42          # specific light
lumen --name "Reading Lamp"        # local alias
```

WiZ bulbs need local communication enabled in the vendor app:
**Settings → Security settings → Allow local communication**. On newer
firmware, choose **All controls**.

### 3 · Drive it

```sh
lumen                                                   # TUI
lumen --host 192.168.1.42 --temp 3400 --brightness 70   # exact, exit
lumen --comment                                         # mood prompt
lumen comment "I'm eating dinner"                       # one-shot mood
lumen comment "I'm studying and the light is too dark"
```

When using one-shot text, put flags before the request:
`lumen comment --host 192.168.1.42 "..."`.

Comment mode needs a Jev key; see [Credentials](#credentials).

---

## Credentials

Comment mode needs a TypeSafe Jev API key. Normal TUI and exact control do not.

```sh
mkdir -p ~/.config/lumen
$EDITOR ~/.config/lumen/jev.env
chmod 600 ~/.config/lumen/jev.env
```

```dotenv
JEV_API_KEY=replace-me
JEV_MODEL=jev-1.14.0
JEV_BASE_URL=https://api.typesafe.ai/v1/systemone
```

Environment variables override the file:

```sh
export JEV_API_KEY=...
export JEV_MODEL=jev-1.14.0
export JEV_BASE_URL=https://api.typesafe.ai/v1/systemone
```

`TYPESAFE_API_KEY` is accepted as a key alias.

> **No keys in this repository.**
> `.env` and `.env.local` are ignored. The credential file lives outside the
> repo at `~/.config/lumen/jev.env` with mode `0600`. Session state is separate:
> `~/Library/Application Support/lumen/config.json` on macOS,
> `~/.config/lumen/config.json` on Linux.

---

## Privacy boundary

| Data | Normal TUI / exact flags | Comment mode |
|---|---|---|
| Prompt text | never sent | sent to Jev |
| Current power / brightness / temperature | LAN only | sent to Jev |
| Hardware ranges | LAN only | sent to Jev |
| Local time, day, time of day, timezone | never sent | sent to Jev |
| Light name / IP | LAN only | **not sent** |
| WiZ commands | LAN | LAN |
| Telemetry | none | none |

Comment mode needs outbound HTTPS to `api.typesafe.ai`. Everything else stays
on your network.

> **Prompt injection is bounded.**
> Jev has no tools. It can only choose one of three power states, one of eight
> activities, and two scores on fixed scales. The worst case is a suboptimal
> light setting inside the driver’s clamped ranges.

---

## AI-native workflows

| Human | Script / agent |
|---|---|
| `lumen --comment` then type | `echo "I'm studying" \| lumen comment --host 192.168.1.42` |
| `lumen comment "I'm going to sleep"` | `lumen --temp 3400 --brightness 70` for exact values |
| TUI for live control | Read plain stdout; diagnostics go to stderr |

### Output contract

| Context | stdout | stderr |
|---|---|---|
| TTY, prompt mode | color result card | `▍ Describe the lighting…` + `lumen: asking Jev…` |
| TTY, inline text | color result card | `lumen: asking Jev…` |
| Piped / redirected | `Study Lamp: 52% brightness, 4087 K` or `Study Lamp: off` | `lumen: asking Jev…` |
| Error | — | `lumen: ...`, exit `1` |

Agents should use exact flags when a numeric value is specified, and comment
mode when the user describes a mood or activity. The agent playbook lives at
[`.opencode/skills/lumen/SKILL.md`](.opencode/skills/lumen/SKILL.md).

### Why this is AI-native, not AI-dependent

| Typical smart-light CLI | lumen |
|---|---|
| Only flags and keybindings | Natural language + flags + TUI |
| A model writes prose | Jev returns typed choices and scores |
| A model can do anything | The model can only answer the declared schema |
| Cloud in the control path | Cloud only at the intent edge |
| Human-only | Human, script, and agent workflows |

---

## Project map

```text
.
├── main.go                  flags, comment prompt, light selection, entry point
├── output.go                result card, styled prompt, plain fallback
├── output_test.go
├── main_test.go
├── internal/
│   ├── jev/                 typed TypeSafe System One HTTP client
│   └── mood/                decision schema, validation, deterministic mapping
├── light/                   Light + Driver interfaces, registry, discovery
├── wiz/                     WiZ UDP driver, registration, state, writes
├── config/
│   ├── config.go            last light + aliases
│   └── env.go               JEV_* credential loading
├── ui/                      Bubble Tea model + Lip Gloss views
├── .opencode/skills/lumen/  agent playbook
└── README.md
```

Tests live beside their packages as `*_test.go`.

---

## Add a driver

A driver is one `Light` implementation plus one `Driver` implementation.
Everything else — discovery, the `s` switcher, aliases, last-light reconnect,
comment mode, and the result card — works unchanged. See
[`light/light.go`](light/light.go) for the documented interfaces.

```go
type Light interface {
    Driver() string
    Address() string
    Label() string
    Ranges() Ranges
    State() (State, error)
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

1. Create a package (for example `hue/`) implementing both interfaces.
2. Register it: `func init() { light.Register(Driver{}) }`.
3. Blank-import it in `main.go` beside the WiZ driver.

Drivers clamp to their own hardware ranges; the UI and comment mode need no
per-device knowledge. [`wiz/`](wiz/) is the complete reference implementation.

---

## Quality gates

| Gate | Command |
|---|---|
| Build | `go build ./...` |
| Tests | `go test ./...` |
| Race detector | `go test -race ./...` |
| Vet | `go vet ./...` |
| Format | `gofmt -l .` |
| Module hygiene | `go mod tidy -diff` |

The Jev client is tested with `httptest`; mood mapping and card rendering are
deterministic; config parsing has standalone tests. WiZ behavior is currently
verified against hardware rather than a test suite.

---

## Troubleshooting

| Symptom | Fix |
|---|---|
| **No lights found** | Confirm same subnet; disable router AP isolation; check local control in the vendor app |
| **WiZ commands rejected** | Set local control to **All controls** in the WiZ app |
| **Discovery flaky** | Allow outbound UDP `38899` through the firewall |
| **`JEV_API_KEY is not set`** | Add it to `~/.config/lumen/jev.env` or export it |
| **`jev: http 401`** | Key invalid or expired; rotate it |
| **Comment mode cannot reach Jev** | Jev is hosted; use `--temp` / `--brightness` for fully local control |
| **No TTY** | Pipe the request into `lumen comment`, or use exact flags |
| **No card when piped** | Expected: piped output is a plain line for scripts |

---

## Roadmap

- [x] WiZ discovery, state, writes, and TUI
- [x] Typed Jev comment mode with a visual result card
- [x] Agent skill and machine-friendly piped output
- [ ] Hue, Kasa, ESPHome, and MQTT drivers
- [ ] Color, RGB, and scene support
- [ ] Multi-light intent routing
- [ ] Release binaries and CI

---

## Contributing

Issues and pull requests are welcome. New drivers are the most valuable
contribution. Keep the project small, local-first, and dependency-light.

Before opening a PR:

```sh
go test ./...
go test -race ./...
go vet ./...
gofmt -l .
go mod tidy -diff
```

Never commit credentials. Use `~/.config/lumen/jev.env` or environment
variables; `.env` and `.env.local` are ignored.

## License

[MIT](LICENSE)
