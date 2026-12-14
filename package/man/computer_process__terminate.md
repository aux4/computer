#### Description

Request a normal exit using SIGTERM or Windows WM_CLOSE. A Windows process without a window may refuse. Check with `process wait`.

#### Usage

```bash
aux4 computer process terminate --pid <value> [--provider <value>]
```

- `--pid`  Explicit positive process ID.
- `--provider`  Provider to use: mac, linux or win (default: the one for this operating system; env AUX4_COMPUTER_PROVIDER).

#### Example

```bash
aux4 computer process terminate --pid 1234
```
