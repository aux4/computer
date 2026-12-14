#### Description

Wait until the original PID exits, or return an error after the timeout. An absent process counts as exited.

#### Usage

```bash
aux4 computer process wait --pid <value> [--timeout <value>] [--provider <value>]
```

- `--pid`  Explicit positive process ID.
- `--timeout`  Maximum wait, for example 500ms or 30s.
- `--provider`  Provider to use: mac, linux or win (default: the one for this operating system; env AUX4_COMPUTER_PROVIDER).

#### Example

```bash
aux4 computer process wait --pid 1234 --timeout 10s
```
