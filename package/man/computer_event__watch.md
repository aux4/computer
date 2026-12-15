#### Description

Subscribe to native desktop events. Keyboard events omit typed characters.

#### Usage

```bash
aux4 computer event watch [--timeout <value>] [--limit <value>] [--provider <value>]
```

- `--timeout`  Duration such as 5s. Verification defaults to 5s.
- `--limit`  Stop after emitting this many events.
- `--provider`  Provider to use: mac, linux or win (default: the one for this operating system; env AUX4_COMPUTER_PROVIDER)
