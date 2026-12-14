#### Description

Force exit without a save prompt. Unsaved work may be lost. Try `process terminate` first.

#### Usage

```bash
aux4 computer process kill --pid <value> [--provider <value>]
```

- `--pid`  Explicit positive process ID.
- `--provider`  Provider to use: mac, linux or win (default: the one for this operating system; env AUX4_COMPUTER_PROVIDER).

#### Example

```bash
aux4 computer process kill --pid 1234
```
