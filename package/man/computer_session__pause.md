#### Description

Pause observation and clear the cached view.

A session shares the latest sample in memory. If omitted, the session name is `default`. Pause discards the view. Stop ends observation. The automation stop switch is independent.

#### Usage

```bash
aux4 computer session pause [--name <value>] [--provider <value>]
```

- `--name`  Session name, using letters, digits, _ or -.
- `--provider`  Provider to use: mac, linux or win (default: the one for this operating system; env AUX4_COMPUTER_PROVIDER)

#### Example

```bash
aux4 computer session pause editor
```
