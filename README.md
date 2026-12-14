# SC Missile Alert

Audio alerts for radar warnings, missile locks, and incoming missiles in Star Citizen.

## Usage

[Enable telemetry in Star Citizen](https://github.com/Sokren/sc-telemetry-deck#1-enable-telemetry-in-star-citizen), then run the executable. The app connects automatically and reconnects if the game restarts.

| Flag | Description |
| --- | --- |
| `-demo` | Preview the alert sounds and exit |
| `-addr` | Telemetry address (default `127.0.0.1:2942`) |

Press Ctrl+C to quit.

Linux users may need to run `chmod +x sc-missile-alert-linux-amd64` first.

## Building

Requires Go 1.26 or later.

```sh
go build .
```

Alternatively, use `make release` to build Windows and Linux binaries.

## License

[MIT](LICENSE)
