#### Description

Run a foreground input action in a control session.

#### Usage

```bash
aux4 computer session execute [--name <value>] [--action <value>] [--args <value>] [--provider <value>]
```

- `--name`  Session name, using letters, digits, _ or -.
- `--action`  Input action, for example keyboard press or mouse move.
- `--args`  JSON object of string arguments.
- `--provider`  Provider to use: mac, linux or win (default: the one for this operating system; env AUX4_COMPUTER_PROVIDER)
