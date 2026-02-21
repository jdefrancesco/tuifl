# tuifl

A tiny terminal beat machine!

`tuifl` is a terminal DAW/Beat machine. Think of it as Fruity Loops in the terminal. I am sure you always
wanted that right? Ya neither do I but here it is anyway. This is my first "Vibe Coded" project... So it was pretty boring to let the work be offloaded to an LLM while I acted as a manager reviewing the code. Is this
programming now because it has sucked the magic from it. Sorry.. Off topic. Anyway here some more info 
to get you making bangers in your bash shell or zsh or whatever the hell.

## Features

- 16-step sequencer with multiple tracks
- Per-step velocity
- Per-track volume + mute
- Realtime built-in synth voices (via `oto`)
- Simple preset loader

## Controls

- Move cursor: arrow keys or `h`/`j`/`k`/`l`
- Play/stop: `space`
- Toggle step on/off: `enter` or `x`
- Set step velocity: `1`-`9` (0.1-0.9), `0` (1.0)
- BPM: `+`/`-`
- Instrument (selected track): `i` / `I`
- Track volume: `]` / `[`
- Mute track: `m`
- Clear track: `c`
- Clear all: `C`
- Load preset: `p`
- Quit: `q` (or `ctrl+c`)



## Prereqs

- Go (see `go.mod` for the target version)

## Run

### With Make

```bash
make run
```

### Without Make

```bash
go mod tidy
go run ./cmd/tuifl
```

## Build

```bash
make build
```

## Testing

```bash
make test
```

Audio-related tests are designed to be deterministic and not require an audio device.

### Lint/check (CI-style)

```bash
make check
```

## Coverage

```bash
make cover
make cover-html
```
