#### Description

Move a window so its top-left corner is at --x/--y (screen points); returns the frame before and after.

`aux4 computer window move` runs `aux4 computer <provider> window move` on the provider for this operating system (`mac` on macOS, `linux` on Linux, `win` on Windows), or the one given with `--provider` / `AUX4_COMPUTER_PROVIDER`. A missing provider, or one that speaks another contract version, fails with a JSON error that names the package to install or update.

It sends input or changes state, so it is refused (exit code `1`, `"stopped": true`) while the stop switch is on (`aux4 computer stop`), and the provider records it in the action log (`aux4 computer log`).

`--mode auto` (default) acts in the background and falls back to real foreground input only when the platform can't do it in the background (the result then has `fallbackReason` and `restored`); `--mode background` returns an error instead; `--mode foreground` always uses real input.

Platform specifics: `aux4 computer provider notes` and the provider's own page, e.g. `aux4 aux4 man computer mac window move`.

With the default `--format interactive`, successful actions on an app include the updated `state` when available. If `stateNote` appears, inspect the app before continuing. Use `--format json` for the original receipt.

#### Usage

```bash
aux4 computer window move [--app <value>] [--title <value>] [--index <value>] [--x <value>] [--y <value>] [--mode <value>] [--provider <value>] [--format interactive|json]
```

--app       App whose window to use: name or platform id (default: the frontmost app)
--title     Window title (exact, then contained; case-insensitive); default: the app's main window
--index     Window index from 'window list' (instead of --title)
--x         Screen x of the window's top-left corner (negative: --x=-100)
--y         Screen y of the window's top-left corner
--mode      auto (default): act in the background, fall back to bringing the app forward only if that isn't possible; background: never fall back (error instead); foreground: bring the app forward first (provider default: auto)
--provider  Provider to use: mac, linux or win (default: the one for this operating system; env AUX4_COMPUTER_PROVIDER)

#### Example

```bash
aux4 computer window move --app TextEdit --title notes --x 200 --y 150
```

```json
{
  "action": "move",
  "after": {
    "frame": {
      "height": 422,
      "width": 656,
      "x": 200,
      "y": 150
    },
    "fullscreen": false,
    "index": 0,
    "minimized": false,
    "ref": "0",
    "title": "notes.txt"
  },
  "app": "TextEdit",
  "before": {
    "frame": {
      "height": 422,
      "width": 656,
      "x": 152,
      "y": 73
    },
    "fullscreen": false,
    "index": 0,
    "minimized": false,
    "ref": "0",
    "title": "notes.txt"
  },
  "method": "AXPosition",
  "mode": "background",
  "requested": {
    "x": 200,
    "y": 150
  }
}
```

#### Action feedback

Use `--feedback auto|changes|state|screen|none` to select feedback. Screen saves a temporary PNG. Add `--stable 300ms` to wait for a quiet accessibility view with auto, changes or state.

Use `--expect-text` and/or `--expect-role`, or `--expect-dialog true|false`, with an optional `--timeout 5s`. Check `executed`, `changed`, `verified` and `elapsed` in the receipt. Failed verification exits nonzero after the action. Inspect before retrying.
