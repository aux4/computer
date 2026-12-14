#### Description

Pause the selected process. Resume it with `process resume`. This leaves the automation stop switch unchanged.

#### Usage

```bash
aux4 computer process suspend --pid <value> [--provider <value>]
```

- `--pid`  Explicit positive process ID.
- `--provider`  Provider to use: mac, linux or win (default: the one for this operating system; env AUX4_COMPUTER_PROVIDER).

#### Example

```bash
aux4 computer process suspend --pid 1234
```
