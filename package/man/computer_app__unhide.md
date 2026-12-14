#### Description

Show a hidden app again without bringing it to the front.

`aux4 computer app unhide` runs `aux4 computer <provider> app unhide` on the provider for this operating system (`mac` on macOS, `linux` on Linux, `win` on Windows), or the one given with `--provider` / `AUX4_COMPUTER_PROVIDER`. A missing provider, or one that speaks another contract version, fails with a JSON error that names the package to install or update.

It sends input or changes state, so it is refused (exit code `1`, `"stopped": true`) while the stop switch is on (`aux4 computer stop`), and the provider records it in the action log (`aux4 computer log`).

Platform specifics: `aux4 computer provider notes` and the provider's own page, e.g. `aux4 aux4 man computer mac app unhide`.

With the default `--format interactive`, successful actions on an app include the updated `state` when available. If `stateNote` appears, inspect the app before continuing. Use `--format json` for the original receipt.

#### Usage

```bash
aux4 computer app unhide <app> [--provider <value>] [--format interactive|json]
```

--app       Application name or platform id (required)
--provider  Provider to use: mac, linux or win (default: the one for this operating system; env AUX4_COMPUTER_PROVIDER)

#### Example

```bash
aux4 computer app unhide TextEdit
```

```json
{
  "app": "TextEdit",
  "before": {
    "hidden": true
  },
  "changed": true,
  "hidden": false,
  "method": "NSRunningApplication.unhide",
  "mode": "background",
  "pid": 86813
}
```
