# Lumen

Control WiZ lights from a Mac terminal. Use the dashboard, set exact values in
a script, or describe the lighting you want. Discovery and manual control run
on your LAN. Only comment mode contacts Jev.

The `main` branch uses [Blood](https://blood-lang.org/) 0.0.24 and its
`tui` package. The previous implementation is on the
[`go` branch](https://github.com/lohitcode/lumen/tree/go).

## Install

Use an Apple silicon Mac with macOS 15 or later, Xcode Command Line Tools,
and [Blood 0.0.24](https://github.com/anomalyco/blood/releases/tag/v0.0.24).
Blood is in pre-alpha. The manifest pins the compiler and `package.lock`
records the dependency revisions.

```sh
blood pkg fetch
blood build -o ./lumen
mkdir -p ~/.local/bin
install -m 755 ./lumen ~/.local/bin/lumen
```

Put `~/.local/bin` on your `PATH`. The installed executable runs on its own.

## Dashboard

Run `lumen` to reconnect to your last light or discover bulbs on the network.
Use `lumen --host 192.168.1.42` to select a specific address. Allow local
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
lumen --brightness 70 --temp 3400
lumen --host 192.168.1.42 --name "Study Lamp" --brightness 40
lumen --driver wiz --host 192.168.1.42 --temp 4000
```

Exact settings turn the lamp on, read back the result and exit. Brightness
is clamped to 1–100% and white temperature to 2700–6500 K. `--name` also
attempts to update the device. The local alias survives firmware rejection.
Lumen reads the existing `~/Library/Application Support/lumen/config.json`,
including older `last_light.name` entries. Aliases follow IP addresses.

## Comment mode

Set `JEV_API_KEY` in the environment or in `~/.config/lumen/jev.env` with
permissions `0600`. `TYPESAFE_API_KEY` is accepted as a fallback. Optional
settings: `JEV_MODEL` (default `jev-1.14.0`) and `JEV_BASE_URL` (default
`https://api.typesafe.ai/v1/systemone`). Use a trusted HTTPS endpoint;
HTTP is allowed only for tests on `127.0.0.1`.

```sh
lumen --comment
lumen comment "I'm reading before bed"
echo "I'm studying" | lumen comment --host 192.168.1.42
```

Jev receives your request, local clock context, current light settings and
hardware ranges. Lumen asks for activity, power, brightness and warmth.
It maps the two scores to device ranges locally and rejects invalid decisions.
The terminal shows a result card; redirected stdout contains one summary line.
Use exact flags and comment mode in separate commands.

## Development

`main.blood` handles commands and selection. `console.blood` renders the
dashboard. `wiz.blood`, `mood.blood` and `config.blood` handle protocol,
decisions and persistence. `mac.m` bridges to Darwin sockets, interface
addresses, local time and Foundation URLSession for system TLS.

```sh
blood check
blood lint
blood test
blood build -o ./lumen
python3 tests/smoke.py
```

The smoke test uses a temporary home, a pseudo-terminal, a simulated bulb
on loopback UDP port 38899 and a local HTTP endpoint. It needs no API key
or physical bulb.
