# Aquarium

[![CI](https://github.com/lumiocraft/aquarium/actions/workflows/ci.yml/badge.svg)](https://github.com/lumiocraft/aquarium/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/lumiocraft/aquarium?color=555555)](https://github.com/lumiocraft/aquarium/releases/latest) [![License: MIT](https://img.shields.io/badge/license-MIT-2ea44f.svg)](LICENSE)

A little music-reactive pixel fish tank for the corner of your desktop. Six kinds of fish, five color themes, bubbles, seaweed, and a tiny feeding ritual. No dying fish, chores or guilt when you close it.

![Original pixel aquarium, scripted preview](assets/demo.gif)

## Start here on Windows

1. Open [Releases](https://github.com/lumiocraft/aquarium/releases/latest) and download `aquarium-1.0.2-windows-amd64.zip`. That is the build for most PCs; take `aquarium-1.0.2-windows-arm64.zip` only on Windows on ARM.
2. Right-click the ZIP and choose **Extract All**, then keep the folder. There is nothing to install.
3. Open the folder and double-click `aquarium.exe`. A small tank appears in the corner of the screen, with a tray icon next to the clock.
4. Click the tank to sprinkle food. Right-click the tank or the tray icon for themes, fish count, size and the rest.

No installer, login or internet connection is needed. The exe is unsigned, so Windows SmartScreen may say "Windows protected your PC": choose **More info**, then **Run anyway**.

## Play

- Play music or a video in any desktop app: fish move faster with energy, water brightens softly on beats, bubbles speed up, and a small meter pulses along. This reads only the Windows output peak level, not raw audio.
- **React to desktop audio** can be switched off; **Demo rhythm** works without a sound device. **Reduced motion** removes beat hops and brightness pulses.
- Click anywhere in the tank to sprinkle food. Fish turn toward it, eat it and show little hearts. Uneaten food fades away. There is a short cooldown and a cap on particles, so repeated clicking cannot fill the screen forever.
- Drag the tank to move it. Right-click the tank or tray icon for controls.
- Pick **Coral dawn**, **Ember night**, **Meadow pond**, **Peach soda** or **Deep ember**.
- Pick 4, 8, 12 or 18 fish. Clownfish, tang, goldfish, guppy, puffer and betta designs are original pixel doodles, not an accurate marine habitat simulation. Changing the count resets the fish positions.
- Four sizes: 320x200, 640x400, 960x600, 1280x800, drawn with crisp nearest-neighbor pixels.
- Pause, bubbles on/off, optional click-through, hide during fullscreen apps, and opt-in startup.
- Left-click the tray icon to feed at the center. When click-through is on, the tray remains usable.

![Five themes](assets/themes.png)

## Local and simple

No network calls, analytics, microphone, screen capture, keyboard hook, raw audio capture, accounts or cloud sync. A Windows speaker meter supplies one loudness number per sample; nothing is recorded. Position, size, fish count, theme and settings save under `%AppData%\Lumio\Aquarium\config.json`. Fish positions and food are not saved. The tank resets when restarted. Nothing needs feeding while the app is closed.

**Start with Windows** adds a current-user Run entry only when enabled. Turn it off before deleting the executable. Delete the config folder to reset settings. Fullscreen hiding uses Windows' notification-state hint, which is a heuristic, not perfect game detection. The tank is opaque, not a live wallpaper; keep it small or use click-through so it stays out of the way.

Go + plain Win32, no cgo, GUI framework or runtime download. Simulation and render loops slow while paused or hidden. No measured RAM/CPU claim.

## Build

Go 1.22+:

```sh
go test ./...
go vet ./...
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H=windowsgui" -o aquarium.exe .
```

`sh build.sh` or `./build.ps1` creates a portable ZIP. The release workflow builds amd64/arm64 ZIPs and SHA256 checksums.

Preview on any Go platform:

```sh
go run . --export-gif demo.gif
go run . --export-sheet themes.png
```

`aquarium.exe --selftest` opens a window, changes all themes, feeds fish and checks painted pixels before exiting. Unit tests exercise bounded fish, pause, feeding cooldown, food cleanup and theme renders.

## Testing limits

Race tests, model tests, Windows-target vet and amd64/arm64 cross-builds have passed. Preview PNG and GIF frames were inspected. The Windows CI selftest passes on every push (it runs the paint loop headless, so CI shows no tank window). No interactive manual Windows testing yet: fullscreen behavior, multi-monitor positioning/scaling, real audio devices and startup need checking on real PCs. The simulation is for fun, not a model of fish care.

## License

MIT, original code and pixel art. The only external module is `golang.org/x/sys`, BSD-style license, included in NOTICE.md. No assets or code copied from another aquarium project.

---

Made by Lumiocraft - https://github.com/lumiocraft
