<p align="center"><img src="docs/hero.jpg" alt="A white Miyoo Mini Plus on a walnut stand showing the Onion OS docs in MiniBook, on a walnut desk in an old laboratory, with a candlestick, spectacles and a smoked black one lying beside it" width="100%"></p>

[![CI](https://github.com/zakijss/MiniBook/actions/workflows/ci.yml/badge.svg)](https://github.com/zakijss/MiniBook/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/zakijss/MiniBook)](https://github.com/zakijss/MiniBook/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

# MiniBook

The [Onion OS documentation](https://github.com/OnionUI/Onion) on the Miyoo Mini Plus itself, readable without Wi-Fi. Part of [MiniDeck](https://github.com/zakijss/MiniDeck).

- Every page you open is saved on the card; **Download all for offline** saves the rest.
- The release carries a copy of the docs from the day it was built (about 90 KB), so the first open works without Wi-Fi; pages that changed since download again once GitHub can be reached.
- Shows the docs for the installed Onion: an older release that the Onion docs keep apart (4.2, 4.1, 4.0) gets its own pages, any other gets the newest.
- Remembers the page you were reading, your place on each page, and the pages you read lately.

<p align="center"><img src="docs/desk.jpg" alt="From above: a grey Miyoo Mini Plus showing MiniBook's settings and a white one open at the FAQ, on a light wooden desk beside a pair of spectacles" width="100%"></p>

## Install

Open [MiniMart](https://github.com/zakijss/MiniMart) and pick **Apps > MiniBook**: it checks the download and keeps your settings on updates. Or unzip `minibook-VERSION.zip` from [Releases](https://github.com/zakijss/MiniBook/releases/latest) onto the root of the SD card and restart. Every MiniDeck app comes in one zip too: [minideck-all.zip](https://github.com/zakijss/MiniDeck/releases/latest/download/minideck-all.zip).

Needs a Miyoo Mini Plus on Onion OS 4.4, with Wi-Fi. Other devices and firmwares aren't supported.

## Using it

- **X** on a page lists its sections and jumps to one. **L1**/**R1** turn a screenful, **L2**/**R2** jump to the top or bottom of a page or a list.
- **Y** searches the titles of all pages, but the text only of pages saved on the card; the search box and the results say so while some pages aren't saved.
- **START** on a page bookmarks it where you are (or removes the bookmark) and lists your bookmarks. They are on Home too.
- **Recently read** on Home lists the last pages you read, each opening where you left it.
- **START** on Home opens Settings: start on the page you were reading, or clear the saved pages.

## Privacy

Usage data is off unless you turn it on: MiniBook asks once on first run, and **Settings > Usage data** changes it later. When on, it sends a random install ID (shared by the MiniDeck apps on the card), the app's name and version, the device model and Onion version, and which screens you open and for how long. It never sends which pages you read, what you search for or your bookmarks. The server takes your country from the request and does not store your IP address. The data passes through Cloudflare on its way to the developer's server.

## Building

```sh
make check                     # vet, tests, scripts
make package VERSION=1.0.0     # dist/: the release zip, app.json, SHA256SUMS
make deploy HOST=root@miyoo    # build and copy to a device over SSH
```

Go runs in Docker unless you pass `GO=go` (Go 1.27). The interface, themes and networking come from the [MiniDeck library](https://github.com/zakijss/MiniDeck); see its [development notes](https://github.com/zakijss/MiniDeck/blob/main/docs/DEVELOPMENT.md) and [contributing guide](https://github.com/zakijss/MiniDeck/blob/main/CONTRIBUTING.md).

## License

[MIT](LICENSE). Third-party components are listed in [NOTICE](NOTICE). Not made by or affiliated with Miyoo.
