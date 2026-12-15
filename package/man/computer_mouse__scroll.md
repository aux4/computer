#### Description

Scroll down under the mouse or target a particular app.

`aux4 computer mouse scroll` runs `aux4 computer <provider> mouse scroll` on the provider for this operating system (`mac` on macOS, `linux` on Linux, `win` on Windows), or the one given with `--provider` / `AUX4_COMPUTER_PROVIDER`. A missing provider, or one that speaks another contract version, fails with a JSON error that names the package to install or update.

It sends input or changes state, so it is refused (exit code `1`, `"stopped": true`) while the stop switch is on (`aux4 computer stop`), and the provider records it in the action log (`aux4 computer log`).

For targeted actions, `--mode auto` (default) acts in the background and falls back to real foreground input only when the platform can't do it in the background (the result then has `fallbackReason` and `restored`); `--mode background` returns an error instead; `--mode foreground` always uses real input.

Platform specifics: `aux4 computer provider notes` and the provider's own page, e.g. `aux4 aux4 man computer mac mouse scroll`.

With the default `--format interactive`, successful actions on an app include the updated `state` when available. If `stateNote` appears, inspect the app before continuing. Use `--format json` for the original receipt.

With no target, `mouse scroll` sends a wheel event at the current mouse position without moving the pointer.
It scrolls down by about 200 pixels. Use `--direction up` to reverse it or `--direction down --dy 400` to set the distance.
An explicit direction uses the magnitude of `--dy`. A horizontal-only `--dx` keeps vertical movement at zero.
Pass `--app`, coordinates, or `--mode background` for app-targeted scrolling. Signed `--dy` alone keeps the provider convention. Negative scrolls down on macOS and Linux, positive on Windows.

#### Usage

```bash
aux4 computer mouse scroll [--direction up|down] [--x <value>] [--y <value>] [--dx <value>] [--dy <value>] [--app <value>] [--mode <value>] [--provider <value>] [--format interactive|json]
```

--x         X coordinate to scroll at: relative to the app's window with --app, screen points without
--y         Y coordinate to scroll at: relative to the app's window with --app, screen points without
--dx        Horizontal scroll delta in pixels (provider default: 0)
--dy        Vertical scroll delta in pixels (provider default: 0)
--app       App to target instead of the pointer
--mode      auto (default): act in the background, fall back to real input only if that isn't possible; background: never fall back (error instead); foreground: always use real input (provider default: auto)
--provider  Provider to use: mac, linux or win (default: the one for this operating system; env AUX4_COMPUTER_PROVIDER)

#### Example

```bash
aux4 computer mouse scroll
aux4 computer mouse scroll --direction up
aux4 computer mouse scroll --direction down --dy 400
```

```bash
aux4 computer mouse scroll --app TextEdit --x 290 --y 250 --dy=-400
```

```json
{"app":"TextEdit","dx":0,"dy":-400,"method":"accessibility","mode":"background","screen":{"x":442,"y":323},"vertical":0.317}
```

#### Action feedback

Use `--feedback auto|changes|state|screen|none` to select feedback. Screen saves a temporary PNG. Add `--stable 300ms` to wait for a quiet accessibility view with auto, changes or state.

Use `--expect-text` and/or `--expect-role`, or `--expect-dialog true|false`, with an optional `--timeout 5s`. Check `executed`, `changed`, `verified` and `elapsed` in the receipt. Failed verification exits nonzero after the action. Inspect before retrying.
