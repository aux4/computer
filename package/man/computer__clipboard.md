#### Description

Clipboard commands, dispatched to the provider for this operating system: `copy` (put text on the clipboard, or copy
an app's selection), `paste` (paste into an app) and `clipboard read`. `copy` and `paste` are refused by the stop switch;
`clipboard read` is read-only.

Use `write --file` and `read --output` for UTF-8 or PNG files. Watch reports changes without exposing contents. Write and clear respect the stop switch.

#### Usage

```bash
aux4 computer clipboard <copy|paste|read|formats|clear|watch|write> [flags]
```

#### Example

```bash
aux4 computer clipboard read
```
