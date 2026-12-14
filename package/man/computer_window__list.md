#### Description

List all visible windows, or the windows of one app including minimized windows. With no arguments, list visible windows across applications. With `--app`, list the target app’s windows including minimized windows. Use the resulting index with other window commands.

#### Usage

```bash
aux4 computer window list [--app <value>] [--provider <value>]
```

- `--app`  App name or platform identifier. Omit for all visible windows.
- `--provider`  Provider to use: mac, linux or win (default: the one for this operating system; env AUX4_COMPUTER_PROVIDER).

#### Example

```bash
aux4 computer window list --app Editor
```
