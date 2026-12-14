#### Description

Continue the selected process. The root `resume` command controls the automation stop switch.

#### Usage

```bash
aux4 computer process resume --pid <value> [--provider <value>]
```

- `--pid`  Explicit positive process ID.
- `--provider`  Provider to use: mac, linux or win (default: the one for this operating system; env AUX4_COMPUTER_PROVIDER).

#### Example

```bash
aux4 computer process resume --pid 1234
```
