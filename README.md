<p align="center">
  <img src="docs/banner.png" alt="bittorrent-go" width="820" />
</p>

[![progress-banner](https://backend.codecrafters.io/progress/bittorrent/3523ef3e-1f20-4202-a332-ff06be76f819)](https://app.codecrafters.io/users/alex-popov-tech?r=2qF)

# 🧲 BitTorrent Client in Go

> A from-scratch BitTorrent client that parses `.torrent` files, talks to HTTP
> trackers, and downloads real files from a peer swarm over the raw peer wire
> protocol — including **magnet links**, where even the torrent metadata itself
> is fetched from peers (BEP 9/10). No torrent libraries.

![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
![Protocol](https://img.shields.io/badge/protocol-Peer%20Wire%2FTCP-1f6feb)
![Encoding](https://img.shields.io/badge/encoding-bencode%20%2B%20SHA--1-8957e5)
![Magnet](https://img.shields.io/badge/magnet-BEP%209%2F10%20ut__metadata-2ea44f)

Built as the [CodeCrafters "Build Your Own BitTorrent"](https://app.codecrafters.io/courses/bittorrent/overview)
challenge — completed end to end, including the full **magnet links extension**:
extension handshakes and downloading the info dictionary from peers.

---

## ✨ What it does

- **Bencode codec by hand** — parses and serializes all four types (strings,
  integers, lists, dicts) straight from bytes; used for `.torrent` files,
  tracker responses, and extension messages alike.
- **Parses `.torrent` files** — announce URL, piece length, per-piece SHA-1
  hashes, and the **info-hash** (SHA-1 of the re-bencoded info dict) that
  identifies the torrent everywhere else.
- **Talks to HTTP trackers** — announce request with info-hash, peer id, and
  progress counters; decodes the compact `6-bytes-per-peer` response and
  refreshes the swarm on the tracker's interval.
- **Speaks the peer wire protocol** — the 68-byte handshake, then length-prefixed
  messages: `choke`/`unchoke`, `interested`, `bitfield`, `request`, `piece`,
  keep-alives.
- **Downloads pieces in 16 KiB blocks** — requests blocks, reassembles them, and
  SHA-1-verifies every piece against the torrent's hash before writing it at the
  right offset.
- **Downloads whole files concurrently** — a work-queue of pieces served by a
  goroutine per peer, with peers joining/leaving as the tracker list refreshes
  and failed pieces re-queued.
- **Magnet links** — parses `magnet:?xt=urn:btih:…`, announces extension support
  in the handshake, negotiates ids via the **extension handshake (BEP 10)**, and
  fetches the info dict piece-by-piece over **`ut_metadata` (BEP 9)** — then
  verifies it against the magnet's info-hash and downloads as usual.

## 🧬 The wire, by hand

Every peer message is a length-prefixed frame:

```
┌────────────────┬────────┬─────────────────────────┐
│  length (u32)  │  id    │        payload          │
└────────────────┴────────┴─────────────────────────┘
  0 = keep-alive   0-3 choke/unchoke/(not)interested
                   4 have · 5 bitfield · 6 request · 7 piece · 20 extended
```

With a magnet link there is no `.torrent` file — the metadata itself comes from
a peer first:

```
 1. handshake        reserved[5] = 0x10                → peer supports extensions
 2. ext handshake    id 20 · ext 0 · {"m":{"ut_metadata":N}, "metadata_size":S}
 3. request          id 20 · ext N · {msg_type:0, piece:i}   × ceil(S / 16384)
 4. data             id 20 · ext N · {msg_type:1, piece:i} + <raw 16 KiB chunk>
 5. verify           SHA-1(all chunks) == info-hash from magnet link
 6. download         proceed exactly as if we had the .torrent file
```

And a file piece is pulled block-by-block, then checked:

```
request {index, begin, length ≤ 16384}  ──▶  piece {index, begin, block}
        └── repeat until piece complete ──▶  SHA-1(piece) == pieces[index] ?
```

## 🏗️ Architecture

```
bittorrent-go/
├── app/
│   └── main.go              # entry → cmd.Dispatch
├── cmd/
│   └── cmd.go               # one func per CLI command
└── internal/
    ├── bencode/             # bencode Marshall / Unmarshall
    ├── torrentfile/         # .torrent + info-dict parsing, info-hash
    ├── network/             # the wire: tracker announce, handshake,
    │                        #   peer messages, extension protocol (BEP 10),
    │                        #   ut_metadata messages (BEP 9)
    └── torrent/             # orchestration: peer pool, piece work-queue,
                             #   magnet metadata fetch, piece verify + save
```

Bytes flow **`network` (frames) → `torrent` (pieces + peers) → disk**, with
`bencode`/`torrentfile` providing the encoding underneath.

## ✅ Progress

| Stage                          | Command                 | Status |
|--------------------------------|-------------------------|:------:|
| Decode bencode                 | `decode`                |   ✅   |
| Parse torrent / info hash      | `info`                  |   ✅   |
| Discover peers                 | `peers`                 |   ✅   |
| Peer handshake                 | `handshake`             |   ✅   |
| Download a piece               | `download_piece`        |   ✅   |
| Download the whole file        | `download`              |   ✅   |
| Parse magnet link              | `magnet_parse`          |   ✅   |
| Extension handshake            | `magnet_handshake`      |   ✅   |
| Fetch metadata from a peer     | `magnet_info`           |   ✅   |
| Magnet: download a piece       | `magnet_download_piece` |   ✅   |
| Magnet: download whole file    | `magnet_download`       |   ✅   |

**Challenge completed** 🎉

## 🚀 Run it

Requires Go `1.26`.

```sh
# With a .torrent file
./your_program.sh info sample.torrent
./your_program.sh peers sample.torrent
./your_program.sh download_piece -o /tmp/piece-0 sample.torrent 0
./your_program.sh download -o /tmp/sample.txt sample.torrent

# With a magnet link — no .torrent file needed
./your_program.sh magnet_info "magnet:?xt=urn:btih:…&tr=…"
./your_program.sh magnet_download_piece -o /tmp/piece-0 "magnet:?…" 0
./your_program.sh magnet_download -o /tmp/sample "magnet:?…"
```

## 📚 Concepts explored

Bencode · SHA-1 content addressing & info-hashes · HTTP tracker protocol ·
the TCP peer wire protocol · piece/block pipelining · concurrent swarm
downloads (goroutines + work queues) · the extension protocol (BEP 10) ·
metadata exchange / `ut_metadata` (BEP 9) · magnet URIs.
