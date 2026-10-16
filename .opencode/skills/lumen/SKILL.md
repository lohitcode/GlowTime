---
name: Lumen Lights
description: Control WiZ smart lights from the command line with the lumen CLI — discovery, power, brightness, color temperature, and late-night study presets. Use when asked to set, change, or check a light's temperature/brightness, or to pick good lighting for studying or sleep.
---

# Lumen Lights

`lumen` controls WiZ bulbs directly over local UDP (port 38899). No cloud,
no account. It ships as a TUI, plus non-interactive flags for scripting.

## Non-interactive (use these from an agent or script)

```sh
lumen --host <ip> --temp 3400 --brightness 70   # set both, turn on, print, exit
lumen --host <ip> --temp 2700                   # temperature only
lumen --host <ip> --brightness 40               # brightness only
```

- Values are clamped by the driver: **temperature 2700–6500 K**, **brightness 1–100%**.
- Setting either flag powers the light **on** and prints the values read back from
  the bulb, so the output reflects real clamping.
- The light address is the bulb's LAN IP. Omit `--host` to reuse the last light
  and fall back to network discovery.

## Interactive TUI

```sh
lumen --host <ip>          # arrows: ↓ selects Temperature, ←/→ adjust (±100 K)
```

The TUI needs a real terminal (a controlling TTY). It will not render inside a
non-interactive shell or CI job.

## Presets

| Goal | Temp | Brightness |
| --- | --- | --- |
| Active late-night study | 3400 K | 70% |
| Wind-down / last hour before bed | 2700 K | 35–40% |
| Deep focus, daytime | 5000 K | 80–100% |
| Full daylight alertness | 6500 K | 100% |

Late at night, prefer the warm end to limit blue light; raise temperature and
brightness for daytime focus. Dim-but-warm beats bright-and-warm for sleep.

## Labels

`--name "<label>"` stores a display name for a light, keyed by its address.
If a bulb changes IP (new network / DHCP), the name no longer matches — re-run
`--name` for the new address to re-tag it.

## Troubleshooting

- **`broken pipe` / `write: ... unreachable` on the first try** — usually a
  transient ARP miss; retry once.
- **Commands rejected by the bulb** — newer WiZ firmware blocks unsigned local
  commands. In the WiZ app set local control to **"All controls"**
  (Settings → Security settings → Allow local communication).
- **Bulb not found** — confirm the same subnet and disable router AP isolation.
- **No TTY** — expected outside a terminal; use the non-interactive flags instead.
