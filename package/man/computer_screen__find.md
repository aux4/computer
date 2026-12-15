#### Description

Locate a same-size image template or OCR text. Returns image coordinates.

#### Usage

```bash
aux4 computer screen find [--image <value>] [--text <value>] [--input <value>] [--threshold <value>] [--provider <value>]
```

- `--image`  Template PNG or JPEG.
- `--text`  Text to use.
- `--input`  Optional source PNG or JPEG instead of a live capture.
- `--threshold`  Minimum image similarity, greater than zero and up to 1. Default 0.98.
- `--provider`  Provider to use: mac, linux or win (default: the one for this operating system; env AUX4_COMPUTER_PROVIDER)
