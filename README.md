<div align="center">

# ● ports

**What's on :3000?**

A live, calm view of every listening port on your machine: which project
and process own it, how long it's been up, and whether it's reachable from
the network. Open it in the browser or stop it with one key.

[Website](https://ports.srlgpta.xyz) · [Install](#install) · [Usage](#usage) · [Scripting](#scripting)

</div>

```
  ● ports                                           6 listening · live

      PORT  WHAT                 PROJECT              PID   UP  REACH
  YOUR PROJECTS
  ▸  :3000  Next.js              opencabinet        48211   2h  local only
     :5173  Vite                 vidlet-site        51902  14m  local only
  SERVICES
     :5432  PostgreSQL           —                   4213   2d  local only
  APPS & SYSTEM
     :5000  AirPlay Receiver     —                   1185   2d  network
```

## Install

One binary, nothing else to install.

```sh
# Script: macOS / Linux, latest release into ~/.local/bin
curl -fsSL https://ports.srlgpta.xyz/install.sh | sh

# Go (1.26+)
go install github.com/saral-gupta7/ports/cmd/ports@latest

# Or grab an archive for macOS, Linux or Windows:
# https://github.com/saral-gupta7/ports/releases
```

## Usage

Run `ports`. The list refreshes every two seconds and groups what it finds:

- **your projects**: dev servers started inside a project folder, named after its git repo, with the framework recognised (Next.js, Vite, Astro, Django, Rails, `go run` and friends)
- **services**: PostgreSQL, Redis, MongoDB, Docker, OrbStack, Ollama…
- **apps & system**: everything else, including macOS's AirPlay Receiver, the usual surprise on :5000 and :7000

Newcomers are marked with `+` for a few seconds, and anything reachable from
the network is highlighted.

| key | |
|---|---|
| `↑` `↓` | move |
| `enter` / `o` | open `http://localhost:<port>` |
| `x` | stop it (asks first; SIGTERM) |
| `K` | force-stop it (SIGKILL) |
| `c` / `p` | copy the URL / the pid |
| `/` | filter by port, name, project or command |
| `q` | quit |

## Scripting

```sh
ports 3000              # who's on 3000? (or ":3000 is free")
ports kill 3000         # stop it; --force for SIGKILL
ports open 5173         # open it in the browser
ports list              # projects and services as a table; --all for everything
ports list --json       # for scripts
```

## License

MIT

The social card photo is by [Raúl Mermans García](https://unsplash.com/photos/harbor-cranes-silhouetted-against-a-soft-twilight-sky-ruwszmhBnHU) on Unsplash.
