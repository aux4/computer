#### Description

List processes on this computer. Returns a PID-sorted array in `processes` with the parent PID, name and state where available.

#### Usage

```bash
aux4 computer process list [--provider <value>]
```

- `--provider`  Provider to use: mac, linux or win (default: the one for this operating system; env AUX4_COMPUTER_PROVIDER).

#### Example

```bash
aux4 computer process list
```
