# SC Missile Alert

Audio alerts for radar warnings, missile locks, and incoming missiles in Star Citizen.

## Usage

1. In Star Citizen, open `Options` -> `Comms, FOIP, VR & Head Tracking` and enable `Game Telemetry`.
2. Run the executable. If prompted, click **Game Telemetry Passphrase** in the game, paste it into the terminal and press Enter.

The app reconnects automatically if the game restarts. If you regenerate the passphrase, the app asks for the new one.

The app saves the last address and passphrase in these locations:

- Windows `%APPDATA%\sc-missile-alert\config.json`
- Linux `~/.config/sc-missile-alert/config.json` (or under `$XDG_CONFIG_HOME`)

You can delete this file to forget the passphrase.

You should also probably keep **Local Services Access** set to **Local Only** when playing on the same PC. Star Citizen [sends telemetry and passphrases unencrypted](https://github.com/cig-oss/starcitizen-sdk/blob/main/docs/telemetry-service.md), and opening this up can allow other things to potentially see and control your instance.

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
