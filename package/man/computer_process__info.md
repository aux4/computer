#### Description

Show one process by PID. Returns the selected entry in `process`.

#### Usage

```bash
aux4 computer process info --pid <value> [--provider <value>]
```

- `--pid`  Explicit positive process ID.
- `--provider`  Provider to use: mac, linux or win (default: the one for this operating system; env AUX4_COMPUTER_PROVIDER).

#### Example

```bash
aux4 computer process info --pid 1234
```
