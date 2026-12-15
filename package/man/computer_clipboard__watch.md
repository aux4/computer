#### Description

Watch for clipboard changes without printing contents.

#### Usage

```bash
aux4 computer clipboard watch [--interval <value>] [--timeout <value>] [--limit <value>] [--provider <value>]
```

- `--interval`  Delay between checks, such as 250ms.
- `--timeout`  Duration such as 5s. Verification defaults to 5s.
- `--limit`  Stop after emitting this many events.
- `--provider`  Provider to use: mac, linux or win (default: the one for this operating system; env AUX4_COMPUTER_PROVIDER)
