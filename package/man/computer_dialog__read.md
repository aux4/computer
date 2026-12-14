#### Description

Read the current dialog, buttons and fields. Read the dialog and its available buttons. The dialog field is null when no dialog is open.

#### Usage

```bash
aux4 computer dialog read [--app <value>] [--provider <value>]
```

- `--app`  App to check: name or platform id (default: the frontmost app, then system alerts).
- `--provider`  Provider to use: mac, linux or win (default: the one for this operating system; env AUX4_COMPUTER_PROVIDER).

#### Example

```bash
aux4 computer dialog read --app Editor
```
