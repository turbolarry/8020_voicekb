# 8020 Voice KB technical notes

[Install, switch and uninstall](README.md#install-or-update)

## Compatibility

This unsigned community RPM targets the ARM64 Callback 8020 (f671). It requires jolla-keyboard 0.11.13-1.33.1.jolla and tt9-dictionary-en 1.4-1.5.1.jolla. The installer checks the factory English files by SHA-256. Avoid forcing installation after OS changes. If you already installed Compact manually, back it up and remove the manual version first.

Installation adds a separate layout, a sandboxed status app, a voice service and local speech components. The package does not patch Qt, change the physical keypad or overwrite the factory layouts. The active user's keyboard service briefly restarts. First installation enables Compact alongside stock English when available. An upgrade preserves a disabled layout.

## Help and recovery

- **Missing layout** — Close and reopen Settings. If needed, restart the phone and check **Settings → Text input → Keyboards**. Keep the original English layout enabled.
- **Physical keypad only** — Bring up the on-screen keyboard as usual. Compact changes the touch keyboard only.
- **Android keyboard appears** — Select the Sailfish keyboard in Android AppSupport if available. A separate Android keyboard can take precedence.
- **No suggestions** — The editor must support selection, surrounding text and prediction. Some Android apps provide limited information.
- **Voice unavailable** — Use a regular text field. Close other recording apps and try again. The mic is disabled in fields marked hidden, private or incognito.
- **Uninstall** — Switch to English, disable Compact and remove the app while the phone is unlocked. Removal also checks for an active Compact layout and chooses a remaining keyboard. If removal is blocked, restart, unlock and retry.
- **Before a system update** — Switch to English and remove the package. Check for a build matching the new keyboard and dictionary versions before reinstalling.

## Data flow

The status app reads the active and enabled layout settings and requests no optional Sailjail permissions. It does not record audio. The keyboard uses the Sailfish input method. The session service accepts recording requests only from the current owner of the keyboard service name. It keeps a bounded audio buffer in memory and pipes audio to a local recognizer. Results return to the requesting keyboard. The helper may remain idle after dictation. No cloud service, telemetry or online transcription is used.

The layout uses editor-provided text for spelling and stops pending dictation on focus changes. Privacy depends on the editor correctly reporting sensitive fields. Never dictate secrets. An app receiving text may store or sync it according to its own settings.

## Build

Install Python 3, Go 1.27.5, Clang with LLD, bsdtar and nFPM 2.49.2. Put the tools on PATH. The repository includes the layout template, bridge, index builder, icon assets, package scripts and notices. Supply these two upstream inputs locally.

- The original [Sailfish voice worker RPM, version 0.9.6-2 for aarch64](https://github.com/HtheB/futo-keyboard-sailfish/releases/tag/v0.9.6). Download the keyboard RPM without installing it.
- [The pinned Multilingual-39 model](https://github.com/HtheB/futo-keyboard-sailfish/blob/300ec9116cdce7d7a1bd18220ff5ae7b6314dc8e/voice/models/tiny_acft_q8_0.bin).

Run `python3 build.py /path/to/upstream.rpm /path/to/tiny_acft_q8_0.bin`. The builder verifies both inputs and the extracted worker, runs the bridge tests, cross-compiles for ARM64 and writes the RPM and SHA256SUMS to dist/. Build timestamps may affect the checksum. The index builder links against temporary symbol stubs at build time and uses the system SQLite and C libraries at runtime.

The post-install script compiles the spelling index locally from the read-only factory dictionary. It checks the complete layout before placing it in the keyboard directory. The generated file is registered with the RPM for removal. Keep the dictionary, generated layout, local settings and any test recordings out of source control.

## Testing and credits

Version 1.0.0 passed a command-line install, disable, re-enable, removal while selected and reinstall on one 8020. The status app, typing and offline dictation were tested on that phone. The same layout was previously tested in native and Android editors. Installation through Files, other firmware and multi-user setups remain unverified.

See [NOTICE](NOTICE) for component origins. The upstream port’s [modification notice](MODIFIED-NOTICE.md) and [source record](UPSTREAM.md) describe its entire distribution. This package uses only its voice worker and model. No endorsement by Jolla, Commodore or FUTO is implied.
