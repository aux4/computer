#### Description

Read the color and alpha at an image or screen point.

#### Usage

```bash
aux4 computer screen pixel [--x <value>] [--y <value>] [--input <value>] [--provider <value>]
```

- `--x`  Screen X coordinate.
- `--y`  Screen Y coordinate.
- `--input`  Optional source PNG or JPEG instead of a live capture.
- `--provider`  Provider to use: mac, linux or win (default: the one for this operating system; env AUX4_COMPUTER_PROVIDER)
