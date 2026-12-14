#### Description

Pass one executable and a JSON string array of arguments. No shell is implied. Returns the new PID and disconnects standard streams.

#### Usage

```bash
aux4 computer process start --command <value> [--args <value>] [--provider <value>]
```

- `--command`  Executable name or path, run without a shell.
- `--args`  JSON array of strings.
- `--provider`  Provider to use: mac, linux or win (default: the one for this operating system; env AUX4_COMPUTER_PROVIDER).

#### Example

```bash
aux4 computer process start --command aux4 --args '["--help"]'
```
