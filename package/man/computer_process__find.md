#### Description

Matches a case-insensitive substring of the process name. Check the PID before acting.

#### Usage

```bash
aux4 computer process find --name <value> [--provider <value>]
```

- `--name`  Part of a process name.
- `--provider`  Provider to use: mac, linux or win (default: the one for this operating system; env AUX4_COMPUTER_PROVIDER).

#### Example

```bash
aux4 computer process find --name editor
```
