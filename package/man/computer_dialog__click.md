#### Description

Press a dialog button by title. Choose a button title returned by `dialog read`. Check the result before repeating an action.

#### Usage

```bash
aux4 computer dialog click [--app <value>] --button <value> [--mode <value>] [--provider <value>] [--format <value>]
```

- `--app`  App to check: name or platform id (default: the frontmost app, then system alerts).
- `--button`  Button title.
- `--mode`  auto (default): act in the background, fall back to real input only if that isn't possible; background: never fall back (error instead); foreground: always use real input (provider default: auto).
- `--provider`  Provider to use: mac, linux or win (default: the one for this operating system; env AUX4_COMPUTER_PROVIDER).
- `--format`  Agents should omit --format to receive updated controls (interactive). Use json for the raw receipt.

#### Example

```bash
aux4 computer dialog click --app Editor --button "Cancel"
```
