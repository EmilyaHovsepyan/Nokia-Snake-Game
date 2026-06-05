# 🐍 Terminal Snake

A Snake game that runs directly in your terminal — built in Go using raw terminal 
control and ANSI escape codes. No game engine, no GUI library, just pure terminal rendering.

> Built as a learning project to explore Go fundamentals: structs, slices, pointers, 
> goroutines, and raw I/O.

## Features

- Runs in any Unix terminal
- Arrow key controls (↑ ↓ ← →)
- Snake grows when eating food
- Wraps around grid edges
- Food spawns on random empty cells

## Controls

| Key | Action |
|-----|--------|
| ↑ ↓ ← → | Move snake |
| Ctrl+C | Quit |

## Run

```bash
git clone https://github.com/yourusername/snake
cd snake
go mod tidy
go run .
```

## Requirements

- Go 1.22+
- Unix terminal (macOS / Linux)

## Project Status

Work in progress — planned features:
- [ ] Auto-tick (snake moves on its own)
- [ ] Game over on self-collision
- [ ] Score display
- [ ] Multiplayer over TCP