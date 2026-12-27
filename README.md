# GlowTime

GlowTime combines a native macOS menu bar app and the `glowtime` CLI in one
repository. Control WiZ smart lights from the menu bar or terminal, or track
your work with a custom countdown. The timer works without a bulb or API key.
Manual controls use local UDP. Only requests you submit to Jev use its API.

## Menu bar app

On an Apple silicon Mac with macOS 15+, Xcode, and [Blood 0.0.24](https://github.com/anomalyco/blood/releases/tag/v0.0.24):

```sh
bash Mac/install.sh
```

The installer puts both tools in your home directory (`~/Applications` and
`~/.local/bin`). On first install it copies saved light settings and Jev
credentials from the old `lumen` locations if the new files are missing.

Launch **GlowTime** from Applications. Look for the sun in the menu
bar. The app has no Dock icon or desktop widget. macOS controls placement;
hold Command and drag the icon to reposition it. The last tab is remembered.

- **Lights** — Choose a device, search the network, or enter a WiZ address.
  Toggle power, drag brightness and temperature sliders, or apply a preset.
  Choose **Describe your lighting** to type or insert text from your preferred
  dictation app. Press Return or the arrow to submit it to Jev. GlowTime
  doesn't request microphone or speech recognition access.
- **Focus** — Click hours, minutes, or seconds and type `HH:MM:SS`, or adjust
  with arrow keys or scrolling. The first duration is blank (`00:00:00`).
  Return starts work. Pause excludes time, and Stop or R saves elapsed work
  and resets to the last duration. The countdown continues across tab changes,
  closing the panel, sleep, and relaunch. At zero, the enabled chime and
  notification fire once, then the timer counts into negative time until
  you stop or reset it. A 25-minute target followed by 7 minutes of overtime
  records 32 minutes of work. The rolling 24-hour total includes overtime
  and excludes pauses. Pause before stepping away or putting your Mac to sleep.
- **Settings** — Review seven days of focus history, preview a chime, adjust
  volume, and optionally enable notifications, login launch, or focus lighting.
  Focus lighting needs a connected bulb. It sets 85% at 5000 K and attempts
  to restore the previous settings on the same bulb when the session ends.

`Mac/` contains SwiftUI views and Swift networking. `Mac/build.sh` compiles
the shared Blood modules and `Mac/Core` exports into a static library and
links them into the locally ad-hoc-signed app. The app does not invoke the CLI.

## Why move from Go to Blood?

GlowTime’s most common path is local, interactive control. We moved to
[Blood](https://blood-lang.org/) to try its native compilation and built-in
terminal ecosystem while improving that experience. The dashboard now uses
Blood’s official `tui` package for animated meters, clickable controls,
connection status, and Focus, Read, and Relax presets.

On the Mac tested, the Blood build was **89% smaller**, and the dashboard
showed its first frame **34% sooner** while using **59% less peak memory**.
Local commands also used less CPU. Jev comment mode was slower in the local
benchmark, and the new build targets Apple silicon macOS. Blood is still in
pre-alpha, so `main` pins Blood 0.0.24 and the
[`go` branch](https://github.com/lohitcode/GlowTime/tree/go) preserves the original
implementation.

[Install](#install) · [Dashboard](#dashboard) · [Comment mode](#comment-mode) ·
[Benchmark report](#go-vs-blood-benchmark)

## Install

### Command line

Use an Apple silicon Mac with macOS 15 or later, Xcode Command Line Tools,
and [Blood 0.0.24](https://github.com/anomalyco/blood/releases/tag/v0.0.24).
Blood is in pre-alpha. The manifest pins the compiler and `package.lock`
records the dependency revisions.

```sh
blood pkg fetch
blood build -o ./glowtime
mkdir -p ~/.local/bin
install -m 755 ./glowtime ~/.local/bin/glowtime
```

Put `~/.local/bin` on your `PATH`. The installed executable runs on its own.

## Dashboard

Run `glowtime` to reconnect to your last light or discover bulbs on the network.
Use `glowtime --host 192.168.1.42` to select a specific address. Allow local
network access if macOS prompts you. WiZ local communication must be enabled.

| Keys | Action |
| --- | --- |
| ↑ / ↓ or `k` / `j` | Select brightness or temperature |
| ← / → or `h` / `l` | Adjust by 2 percentage points or 100 K |
| `o` or Space | Toggle power |
| `1` | Focus: 90%, 5000 K |
| `2` | Read: 65%, 3800 K |
| `3` | Relax: 25%, 2700 K |
| `s` | Discover lights; choose with ↑ / ↓ and Enter |
| `n` in the switcher | Edit a local alias; Enter saves, blank clears |
| Escape | Cancel editing, leave the switcher, or quit |
| `q` | Leave the switcher or quit the dashboard |

The buttons also accept mouse clicks in supported terminals. Presets turn the
light on immediately. The dashboard polls the selected bulb every two seconds.
Discovery and network timeouts can briefly pause input.

## Scripts

```sh
glowtime --brightness 70 --temp 3400
glowtime --host 192.168.1.42 --name "Study Lamp" --brightness 40
glowtime --driver wiz --host 192.168.1.42 --temp 4000
```

Exact settings turn the lamp on, read back the result and exit. Brightness
is clamped to 1–100% and white temperature to 2700–6500 K. `--name` also
attempts to update the device. The local alias survives firmware rejection.
GlowTime reads the existing `~/Library/Application Support/glowtime/config.json`,
including older `last_light.name` entries. Aliases follow IP addresses.

## Comment mode

Set `JEV_API_KEY` in the environment or in `~/.config/glowtime/jev.env` with
permissions `0600`. `TYPESAFE_API_KEY` is accepted as a fallback. Optional
settings: `JEV_MODEL` (default `jev-1.14.0`) and `JEV_BASE_URL` (default
`https://api.typesafe.ai/v1/systemone`). Use a trusted HTTPS endpoint;
HTTP is allowed only for tests on `127.0.0.1`.

```sh
glowtime --comment
glowtime comment "I'm reading before bed"
echo "I'm studying" | glowtime comment --host 192.168.1.42
```

Jev receives your request, local clock context, current light settings and
hardware ranges. GlowTime asks for activity, power, brightness and warmth.
It maps the two scores to device ranges locally and rejects invalid decisions.
The terminal shows a result card; redirected stdout contains one summary line.
Use exact flags and comment mode in separate commands.

## Go vs. Blood benchmark

These are historical **CLI-only** results from before the GlowTime rename
and the addition of the SwiftUI app. The dashboard below is the terminal UI.

Measured on an **Apple M1 Pro with 16 GiB RAM, running macOS 27.3**. Both
executables were native arm64 builds: Go 1.27.5 at `1555752` and Blood 0.0.24
at `124e6d0`. Percent changes are relative to Go.

### Runtime, CPU, and memory

| Workload | Measure | Go | Blood | Change |
| --- | --- | ---: | ---: | ---: |
| CLI startup (`--help`) | Elapsed | 8.28 ms | 6.68 ms | −19.4% |
| | CPU time | 5.12 ms | 3.99 ms | −22.1% |
| | Peak memory | 9.97 MiB | 5.08 MiB | −49.1% |
| Set brightness and temperature | Elapsed | 10.97 ms | 9.33 ms | −15.0% |
| | CPU time | 6.80 ms | 5.09 ms | −25.2% |
| | Peak memory | 10.93 MiB | 5.33 MiB | −51.3% |
| | WiZ requests | 12 | 12 | No change |
| Dashboard | First frame | 50.35 ms | 33.31 ms | −33.8% |
| | CPU time over a 5-second idle run | 85.17 ms | 46.52 ms | −45.4% |
| | Share of one CPU core | 1.67% | 0.92% | −45.0% |
| | Peak memory | 14.41 MiB | 5.91 MiB | −59.0% |
| | WiZ requests during the run | 6 | 4 | −33.3% |
| Jev comment mode | Elapsed | 12.53 ms | 20.62 ms | +64.6% |
| | CPU time | 7.92 ms | 14.16 ms | +78.9% |
| | Peak memory | 11.88 MiB | 11.99 MiB | +1.0% |
| | WiZ requests | 12 | 11 | −8.3% |

The dashboard saved about **8.5 MiB** of peak memory. Exact controls saved
**1.64 ms** of elapsed time with the same number of WiZ requests. Comment
mode took **8.09 ms longer** despite making one fewer WiZ request. The
benchmark did not isolate the cause of that overhead.

### Code maintained in GlowTime

The Go version has **2,022 production code lines** in this repository.
The Blood version has **682** (528 Blood and 154 Objective-C), **66.3% fewer**.
Both counts include the code GlowTime developers write to call external libraries.
The implementation behind each call contributes zero lines to either total.

| Application area | Go | Blood build |
| --- | ---: | ---: |
| Commands, light selection, and output | 532 | 142 |
| Interactive dashboard | 561 | 180 |
| Settings and credentials | 157 | 50 |
| Jev requests and lighting decisions | 390 | 83 |
| Light drivers and WiZ protocol | 382 | 73 |
| Shared macOS bridge for networking, time, and file permissions | — | 154 |
| **Total** | **2,022** | **682** |

For example, the Go dashboard calls `tea.NewProgram(…)`, `textinput.New()`,
and `lipgloss.NewStyle()`. The Blood dashboard calls `tui.run(…)`,
`terminal.WakeChannel.open()`, and `v.button("power", power, .Power)`.
Only the lines containing those calls and their arguments in GlowTime count.

**Counting method:** At the two commits above, count each nonblank production
source line once, skipping lines that start with `//` after indentation.
Exclude tests, manifests, lockfiles, documentation, and all dependency source.
Include `mac.m` because GlowTime maintains that bridge. The Go version handles
platform work within its application packages and supports a driver registry;
the Blood version targets WiZ on macOS. Formatting and scope differ, so these
counts measure code maintained here, not developer effort or feature parity.

### Binary size and dependencies

| Measure | Go | Blood | Change |
| --- | ---: | ---: | ---: |
| Default executable | 10.91 MiB | 1.18 MiB | −89.2% |
| Direct dependencies | 4 | 1 | −75.0% |
| Indirect dependencies | 17 | 5 | −70.6% |
| Total declared or locked dependencies | 21 | 6 | −71.4% |

The Go executable was **7.50 MiB** when stripped with `-ldflags='-s -w'`;
the default Blood executable was still **84.3% smaller**. Dependency counts
describe the build requirements and are separate from application code size.

- **Go:** Direct dependencies are Bubble Tea (TUI), Bubbles (components),
  Lip Gloss (styling and layout), and termenv (terminal capabilities).
  Of the 21 modules declared in `go.mod`, 18 contributed packages to the
  macOS build.
- **Blood:** The direct dependency is `tui`. The lockfile also includes
  `terminal`, `ansi`, `fuzzy`, `ui.doc`, and `ui.tokens`, all from the
  official Blood repository. The Objective-C bridge uses Darwin sockets
  and Foundation URLSession for system TLS. System libraries and language
  standard libraries are excluded from both dependency counts.

### How we measured

- **Samples:** Median of 40 CLI startups, 30 exact-control commands, 20
  comment commands, and three 5-second idle dashboard runs per build.
  Each sample starts a fresh process; the two builds ran in alternating
  order. Two warm-up runs per build were discarded for each short command.
- **Timing and memory:** Wall time uses a monotonic clock. CPU time is user
  plus system time, and memory is peak resident set size from macOS. The
  dashboard ran in an 80 × 24 pseudo-terminal. First-frame timing stops at
  the first `Brightness` label. The dashboard samples include startup and exit.
- **Network:** A WiZ simulator on the same Mac exercised the legacy
  `setState` fallback. Jev used a local HTTP endpoint with a fixed response.
  The results exclude physical bulb latency, cloud latency, and live TLS
  handshakes.

These measurements compare two versions of GlowTime. Differences in terminal
rendering, WiZ polling, HTTP transport, and compiler defaults are part of
the result, so the figures are not a general benchmark of Go versus Blood.

## Development

`main.blood` handles commands and selection. `console.blood` renders the
dashboard. `wiz.blood`, `mood.blood` and `config.blood` handle protocol,
decisions and persistence. `mac.m` bridges to Darwin sockets, interface
addresses, local time and Foundation URLSession for system TLS.

```sh
blood check
blood lint
blood test
blood build -o ./glowtime
python3 tests/smoke.py
bash Mac/test.sh
```

The smoke test uses a temporary home, a pseudo-terminal, a simulated bulb
on loopback UDP port 38899 and a local HTTP endpoint. It needs no API key
or physical bulb.
