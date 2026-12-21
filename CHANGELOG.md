# Changelog

All notable changes are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- Usage data, off unless you turn it on: asked once on first run, with a row in Settings to change it. When on, it sends a random install ID, the app's name and version, the device model and Onion version, and which screens you open and for how long. The data passes through Cloudflare; the server keeps the country and not your address. The README's Privacy section says the same.
- An About screen (Settings) with the release, device, Onion version and free memory.
- The release carries the docs from its build day (about 90 KB), so the first open works without Wi-Fi.

### Changed

- On Onion 4.0 to 4.2 the docs for that release are shown instead of the newest.
- Search says that page text is only searched in pages saved on the card, and how many are saved.

## [1.3.1] - 2026-12-07

### Fixed

- An HTTPS error caused by the device's clock being behind now says so, with the date the device thinks it is and how to set the clock (MiniDeck 1.3.3).

## [1.3.0] - 2026-11-28

### Added

- **Recently read** on Home lists the last 12 pages you read, newest first, and opens each where you left it.

### Changed

- Built with MiniDeck 1.3.2, with newer root certificates.

### Fixed

- A page that downloaded but couldn't be written to a full card was counted as saved, so Download all for offline said every page was on the card and never tried it again. It now counts as not saved, and Download all says how many couldn't be saved.

## [1.2.0] - 2026-11-19

### Added

- Bookmarks: **START** on a page bookmarks it where you are, or removes its bookmark, and lists your bookmarks to jump to one. Home lists them too.

### Fixed

- The place on a page is saved within about 20 seconds of the last scroll, not only on the next press, so switching the Miyoo off mid-page keeps it.

## [1.1.1] - 2026-11-12

### Changed

- Reaches the WireGuard and NetBird networks MiniScale 1.2 can join, through its proxy (MiniDeck 1.1.0).

## [1.1.0] - 2026-11-12

### Added

- **X** on a page lists its sections and jumps to the one you pick.
- **L2**/**R2** jump to the first or last row of a list, as they already do on a page.
- Download all for offline says when the list of pages was last checked.
- When the first download of the list of pages fails, **A** tries again instead of closing MiniBook.

### Changed

- Built with Go 1.27.4, with updated dependencies.

## [1.0.3] - 2026-11-08

### Changed

- A failed save says to check that the card has free space.
- Grey and red small text is easier to read (MiniDeck 1.0.3).

## [1.0.2] - 2026-11-03

### Fixed

- A page too large to download in full is no longer saved cut off; the saved copy is kept instead.

## [1.0.1] - 2026-11-02

### Fixed

- The on-screen keyboard (Search) now shows how to leave it: B on an empty field goes back, and the footer shows B Back, or MENU Cancel once there is text (MiniDeck 1.0.1).

## [1.0.0] - 2026-11-02

### Added

- The first release: the Onion OS docs, saved for offline reading, with search, and Settings to start on the last page read and to clear the saved pages.

[Unreleased]: https://github.com/zakijss/MiniBook/compare/v1.3.1...HEAD
[1.3.1]: https://github.com/zakijss/MiniBook/compare/v1.3.0...v1.3.1
[1.3.0]: https://github.com/zakijss/MiniBook/compare/v1.2.0...v1.3.0
[1.2.0]: https://github.com/zakijss/MiniBook/compare/v1.1.1...v1.2.0
[1.1.1]: https://github.com/zakijss/MiniBook/compare/v1.1.0...v1.1.1
[1.1.0]: https://github.com/zakijss/MiniBook/compare/v1.0.3...v1.1.0
[1.0.3]: https://github.com/zakijss/MiniBook/compare/v1.0.2...v1.0.3
[1.0.2]: https://github.com/zakijss/MiniBook/compare/v1.0.1...v1.0.2
[1.0.1]: https://github.com/zakijss/MiniBook/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/zakijss/MiniBook/releases/tag/v1.0.0
