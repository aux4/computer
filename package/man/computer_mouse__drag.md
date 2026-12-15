#### Description

Drag the mouse from one point to another (always real foreground).

`aux4 computer mouse drag` runs `aux4 computer <provider> mouse drag` on the provider for this operating system (`mac` on macOS, `linux` on Linux, `win` on Windows), or the one given with `--provider` / `AUX4_COMPUTER_PROVIDER`. A missing provider, or one that speaks another contract version, fails with a JSON error that names the package to install or update.

It sends input or changes state, so it is refused (exit code `1`, `"stopped": true`) while the stop switch is on (`aux4 computer stop`), and the provider records it in the action log (`aux4 computer log`).

Platform specifics: `aux4 computer provider notes` and the provider's own page, e.g. `aux4 aux4 man computer mac mouse drag`.

With the default `--format interactive`, successful actions on an app include the updated `state` when available. If `stateNote` appears, inspect the app before continuing. Use `--format json` for the original receipt.

#### Usage

```bash
aux4 computer mouse drag --x <value> --y <value> --toX <value> --toY <value> [--provider <value>] [--format interactive|json]
```

--x         Start X coordinate (required)
--y         Start Y coordinate (required)
--toX       End X coordinate (required)
--toY       End Y coordinate (required)
--provider  Provider to use: mac, linux or win (default: the one for this operating system; env AUX4_COMPUTER_PROVIDER)

#### Example

```bash
aux4 computer mouse drag --x 100 --y 200 --toX 400 --toY 200
```

```json
{"from":{"x":100,"y":200},"mode":"foreground","to":{"x":400,"y":200}}
```

#### Action feedback

Use `--feedback auto|changes|state|screen|none` to select feedback. Screen saves a temporary PNG. Add `--stable 300ms` to wait for a quiet accessibility view with auto, changes or state.

Use `--duration 500ms` for timed movement.

Use `--path points.json` instead of coordinates for a path such as `[{"x":10,"y":20},{"x":30,"y":40}]`.

Use `--expect-text` and/or `--expect-role`, or `--expect-dialog true|false`, with an optional `--timeout 5s`. Check `executed`, `changed`, `verified` and `elapsed` in the receipt. Failed verification exits nonzero after the action. Inspect before retrying.
