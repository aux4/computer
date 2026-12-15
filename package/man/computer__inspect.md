#### Description

Inspect the app, window, element, available actions, OCR and pixel at a screen point.

#### Usage

```bash
aux4 computer inspect [--x <value>] [--y <value>] [--app <value>] [--provider <value>]
```

- `--x`  Screen X coordinate.
- `--y`  Screen Y coordinate.
- `--app`  Target app. Defaults to the frontmost app for accessibility.
- `--provider`  Provider to use: mac, linux or win (default: the one for this operating system; env AUX4_COMPUTER_PROVIDER)
