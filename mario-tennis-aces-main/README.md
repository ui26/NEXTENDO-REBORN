<h1 align="center">mario-tennis-aces</h1>

<p align="center">
  <b>Nextendo Network game server for Mario Tennis Aces.</b>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/license-PolyForm%20Shield%201.0.0-orange" alt="License: PolyForm Shield 1.0.0">
  <img src="https://img.shields.io/badge/go-1.23%2B-00ADD8" alt="Go 1.23+">
</p>

---

## What is this?

The NEX game server for **Mario Tennis Aces** on [Nextendo Network](https://nextendo.network). It
handles authentication and matchmaking, speaking the same NEX protocol the retail servers did —
access key `29f267b9` per
[kinnay/NintendoClients](https://github.com/kinnay/NintendoClients)' Game Server List (server ID
`23932A00`).

It is built on the [**nextendo-nex**](https://github.com/NextendoNetwork/nextendo-nex) core (PRUDP
transport, RMC layer, common service protocols) and follows the same shape as
[`arms`](https://github.com/NextendoNetwork/arms): auth (`:443`) + secure NEX endpoints in one
process, P2P gameplay once matched. Unlike SMB35, Tennis Aces has no dedicated Matchmake Extension
Protocol wiki page, so it needs nothing game-specific beyond the generic matchmaking method set.

**Status:** Fully functional besides Rankings page.

- **NEX version** — no public source documents it the way the access key is; started with `40305`
  (same as `arms`, a contemporaneous release) as the best available guess.
- **SecureConnection Pia config** — started with the plain default (`nex.SecureConnectionHandler()`,
  what `mk8` uses); if the client stalls at secure-connect, try
  `nex.SecureConnectionHandlerWithConfig(nex.LegacyPiaConfig())` next, the override `arms` needed.

## Running

```sh
cp example.env .env    # then edit .env
go run .
```

Configuration is entirely through environment variables — see [`example.env`](example.env).

## What this is not

This server ships **no** Nintendo code, keys, or copyrighted assets. It is an independent
reimplementation for use with a community-run replacement service, not affiliated with, endorsed by,
or associated with Nintendo. The NEX access key it uses is a well-known per-title value derivable
from the game itself, not a secret.

## License

Released under the **[PolyForm Shield License 1.0.0](LICENSE.md)** — source-available: read, use,
modify, and self-host, but do not use it to provide a product that competes with Nextendo Network.
