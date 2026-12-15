# aux4/computer

Computer-use for AI agents on any operating system. `aux4 computer <command>` is one command surface — screenshot,
read the accessibility tree, find, OCR, click, type, shortcuts, scroll, drag, menus, dialogs, windows, clipboard and
app control — that runs on the provider for the current OS: `aux4/computer-mac` on macOS, `aux4/computer-linux` on
Linux and `aux4/computer-windows` on Windows. The package also owns what every provider shares: the stop switch, the
action log, the provider contract and its conformance suite, and an AI skill that teaches agents the method.

## Pressing a button by label on Linux

Run `aux4 computer state --app Viewer` and check the action templates. For a unique button, use its exact accessible name.

```bash
aux4 computer element click --app Viewer --label "Zoom In"
```

The Linux provider looks up the visible button again for each press. It rejects ambiguous targets and disabled buttons. The default receipt identifies the pressed control and includes the updated app state when available. Check the displayed value before the next press. If the result is uncertain, inspect the app before trying another action. References and coordinates remain available as separate selectors.

## Installation

```bash
aux4 aux4 pkger install aux4/computer
```

Then install the provider for your operating system (providers depend on `aux4/computer`, so installing a provider
also installs this package):

```bash
aux4 aux4 pkger install aux4/computer-mac      # macOS
aux4 aux4 pkger install aux4/computer-linux    # Linux
aux4 aux4 pkger install aux4/computer-windows  # Windows
```

## Observing changes and controlling input

Use the 2.1 core with a matching provider. Start with `state` for a single view. Use `wait` for a known condition and `watch` when several kinds of change could matter.

```bash
aux4 computer wait --app Editor --change true --stable 500ms --timeout 10s
aux4 computer wait --app Editor --dialog true
aux4 computer wait --app Editor --focus true
aux4 computer wait --app Editor --element 0.3 --enabled true --value Ready
aux4 computer watch --app Editor --interval 250ms --timeout 30s
aux4 computer screen watch --region 10,20,400,300 --limit 1 --timeout 5s
```

The first sample sets the baseline. `--stable` alone can succeed without any change. Add `--change true` to require a transition first. Text, role and disappearance checks still use the provider’s native wait. Run them separately from change checks.

A watch emits one JSON object per change. Events include `element.changed`, `element.added`, `element.removed`, `dialog.opened`, `dialog.closed`, `focused.changed`, `windows.changed` and `screen.changed`. Screen observation compares captured PNGs, returns hashes and removes each temporary image. Use `screen capture` for the actual pixels. A fixed region uses display coordinates and cannot be combined with an app. Sampling can miss brief changes between observations.

### Feedback after an action

```bash
aux4 computer element click --app Editor --element 0.3 --feedback changes --stable 300ms
aux4 computer keyboard press enter --feedback state
```

- `auto` is the shared CLI default for app interactions. It adds `state` and, when a baseline is available, `changed` and `changes`.
- `changes` returns the receipt and differences without a full tree. `changed: false` means the sampled views matched. Check the intended result before retrying an action.
- `state` requests a fresh accessibility view. `screen` explicitly saves a temporary PNG and returns its capture receipt. Remove that file when finished.
- `none` keeps only the action receipt. Direct provider actions default to raw receipts. Supply `--feedback` to opt in.

Use `--stable` with state or change feedback to wait for a quiet period after a successful action. A missing view or `stable: false` never triggers another action.

### Shared observation sessions

```bash
aux4 computer session start editor --app Editor --interval 300ms --timeout 10m
aux4 computer wait --session editor --stable 500ms
aux4 computer session snapshot editor
aux4 computer watch --session editor --timeout 10s
aux4 computer session pause editor
aux4 computer session resume editor
aux4 computer session stop editor
```

The local worker holds the latest observation in memory. `session info` shows its sequence number and `session list` shows active workers. Pause clears the view. Sessions expire after 30 minutes by default. Each session has one target. Use `--source screen` or `--region` at startup for visual checks. The worker polls the provider and clients can reuse the latest sample. It does not record a video or retain event history. The automation stop switch blocks input and leaves read-only observation available.

### Verify an action

```bash
aux4 computer element inspect --app Editor --element 0.3
aux4 computer element click --app Editor --element 0.3 --expect-text Saved --timeout 5s
```

Use `--expect-text`, `--expect-role`, or both to check the result with the provider's wait command. Use `--expect-dialog true` or `false` separately. The default verification timeout is five seconds. The receipt includes `executed`, `verified`, `changed` and `elapsed` in seconds. A null change means comparison was unavailable. On failed verification the command exits nonzero and writes the receipt to stderr. Inspect the result before considering another action. The command never retries the action.

Use the current reference for `element focus`, `invoke`, `expand` or `collapse`. Support depends on the control's native accessibility actions. `element hover` and `element scroll` use the center of the element on the foreground desktop. Make sure the target is visible and unobstructed.

### Inspect the screen

```bash
aux4 computer inspect --x 450 --y 320
aux4 computer screen pixel --x 450 --y 320
aux4 computer screen inspect --x 450 --y 320
aux4 computer screen find --image icon.png --threshold 0.98
aux4 computer screen find --text "Continue"
aux4 computer screen diff --before a.png --after b.png
aux4 computer screen stream --region 10,20,400,300 --limit 2 --timeout 5s
```

`inspect` combines the current app, window, smallest matching control, available actions, color and OCR. Accessibility and OCR failures appear separately. `screen inspect` uses only pixels and OCR. Use `--input image.png` with screen pixel, inspect or find to examine a file. Image matching compares same-size RGB samples, ignores fully transparent template pixels and reports an approximate similarity score. Use 1 for exact matching. Coordinates refer to the captured image. Check scaling before acting on a different display.

`screen diff` reports a pixel count and the smallest rectangle containing every change. Live `screen watch` adds a diff to change events. The rectangle is relative to the captured region. `screen stream` sends an initial PNG and changed frames as base64 JSON Lines. Bound streams with a timeout or frame limit and treat the output as private.

### Clipboard and annotations

```bash
aux4 computer clipboard write --file note.txt
aux4 computer clipboard write --text "Ready"
aux4 computer clipboard formats
aux4 computer clipboard read --output note.txt
aux4 computer clipboard watch --timeout 10s
aux4 computer clipboard clear
aux4 computer overlay highlight --element 0.3 --duration 2s
aux4 computer overlay circle --x 100 --y 100 --radius 30
aux4 computer overlay rectangle --x 10 --y 20 --width 80 --height 40
aux4 computer overlay arrow --x 20 --y 30 --toX 80 --toY 90
aux4 computer overlay text --x 10 --y 20 --text "Click here"
aux4 computer overlay draw --path points.json
aux4 computer overlay clear
```

Use a .png file for clipboard images. Other files use UTF-8. Clipboard watch emits change events without content. Linux compares clipboard data and can miss identical writes. Annotations pass pointer events through to the desktop. Each replaces the previous annotation, expires after three seconds by default and can stay for up to a minute. Draw uses the same path format as mouse drag.

### Control sessions and takeover

```bash
aux4 computer event watch --timeout 5s
aux4 computer session start editor --app Editor --control true
aux4 computer session snapshot editor
aux4 computer session execute editor --action "keyboard press" --args '{"key":"enter"}'
aux4 computer session info editor
aux4 computer session stop editor
```

Observation is the default. Explicit control opens a persistent local input device. Wait for a completed sample before sending an action. The worker accepts keyboard press and hold, plus mouse click, move, hover and drag. Arguments are JSON strings. It serializes requests and invalidates the sample after each action. An app target requires that app to be frontmost at dispatch. Pointer targets must be inside a visible window of the scoped app. Coordinates remain global. App scope cannot prevent another application from taking focus during an action.

Physical input pauses the control session and interrupts its gesture. Press Escape twice within 600 ms while monitoring to activate the shared stop switch. Use `aux4 computer resume` to clear the switch, then `aux4 computer session resume editor` and wait for a fresh snapshot. These controls apply to the session worker. Independent CLI actions still require the shared stop switch. Losing the native monitor pauses execution. Restart the session to reconnect.

`event watch` reports physical input categories without key contents. Linux also reports X11 window and root changes. Windows reports foreground window changes. Accessibility and screenshot watches sample the view periodically. Short transitions can occur between samples.

Linux input and overlays require X11, with XTEST and Shape respectively. Native events require xinput and stdbuf with access to the XInput2 root subscription. Clipboard file operations use xclip. macOS requires Input Monitoring for control sessions, Accessibility for input and Screen Recording for live pixels. Windows uses an interactive desktop and Windows PowerShell for clipboard files and overlays.

### Foreground input

```bash
aux4 computer mouse hover --x 100 --y 200 --duration 300ms
aux4 computer keyboard hold shift --duration 500ms
aux4 computer mouse down --button left
aux4 computer mouse move --x 120 --y 250 --duration 300ms
aux4 computer mouse up --button left
aux4 computer mouse drag --path points.json --duration 1s
```

A path is a JSON array such as `[{"x":20,"y":40},{"x":80,"y":60},{"x":90,"y":120}]`. Use 2 to 4096 integer points. Foreground input goes to the active desktop. Check focus first. Pair `down` with `up`. The owner releases after 15 seconds by default, after a specified duration of at most one minute, or when automation stops. Linux requires X11 and XTEST. macOS requires Accessibility permission.

## Quick Start

```bash
aux4 computer provider list                         # which provider this OS uses, its contract and capabilities
aux4 computer state --app Calculator            # controls of the app, each with a ref
aux4 computer element find "7" --app Calculator         # elements whose label contains "7"
aux4 computer element click --element 0.0.3.1 --app Calculator
aux4 computer screen capture --app Calculator --annotate true
```

Every command prints one JSON object on stdout; errors are a JSON object on stderr (`{"error": "..."}`) with exit
code `1`.

## How commands reach the provider

`aux4 computer <command> [flags]` runs `aux4 computer <provider> <command> [flags]`:

- **Provider choice** — `mac` on macOS, `linux` on Linux, `win` on Windows. `--provider <name>` (or the
  `AUX4_COMPUTER_PROVIDER` environment variable) picks one explicitly.
- **Flags** — the shared command selects the output format and forwards your input. Values reach
  the provider byte for byte: quotes, `$(...)`, spaces and leading dashes are never re-interpreted. Negative numbers
  need `=` (`--x=-200`).
- **Output and exit code** — errors retain the provider’s exit code. Use `--format json` for native output on commands that support formatting.
- **Missing provider** — a clear error names the package to install:

  ```json
  {"error":"No computer provider 'linux' is installed. Install it with: aux4 aux4 pkger install aux4/computer-linux","package":"aux4/computer-linux","provider":"linux"}
  ```

- **Incompatible provider** — a provider whose `provider info` reports another contract version is refused, with the
  contract it reports (`contract`) and the one this package needs (`expected`). A provider without `provider info` is listed as `legacy` and cannot receive actions.
- **Stop switch** — while it's on, input and state-changing commands are refused before they reach the provider.

On Windows, use `--provider win`.

## Version 2 command groups

Use the 2.1 core and a matching provider. The public groups are `app`, `window`, `mouse`, `keyboard`, `clipboard`, `screen`, `element`, `menu`, `dialog`, `process`, `session` and `provider`.
The root retains `state`, `wait`, `watch`, `stop`, `resume` and `log`. Run `aux4 computer <group> --help` for options.

```bash
aux4 computer app list
aux4 computer window list
aux4 computer element find Save --app Editor
aux4 computer element click --app Editor --element 0.1
aux4 computer menu list --app Editor
aux4 computer menu click --app Editor --path "File > Save"
aux4 computer dialog read --app Editor
aux4 computer dialog click --app Editor --button "Cancel"
```

Use current references from the app. `window list` shows visible windows across apps. Add `--app` for one app’s windows, including minimized ones.

## Local processes

```bash
aux4 computer process list
aux4 computer process find --name editor
aux4 computer process info --pid 1234
aux4 computer process start --command aux4 --args '["--help"]'
aux4 computer process wait --pid 1234 --timeout 10s
```

The core runs local processes for each platform. `start` accepts an executable and a JSON array of strings, starts it without an implicit shell and returns its PID. Standard streams are disconnected.
Use `process suspend --pid 1234` and `process resume --pid 1234` to pause and continue a process.
`process terminate` requests shutdown with SIGTERM or Windows WM_CLOSE. Windows requires a window for this request.
`process kill` forces exit and can lose unsaved work. Both require an explicit `--pid`. The stop switch blocks all process changes, including `process resume`.
The commands check ownership and protect the current command, its ancestors and critical system processes. The log omits launch arguments.

## Mouse and keyboard

Use `aux4 computer mouse --help` for pointer commands and `aux4 computer keyboard --help` for text and keys.
Version 2 requires grouped commands. Update the core and platform package together.

```bash
aux4 computer mouse cursor
aux4 computer mouse move --x 100 --y 200
aux4 computer mouse click --x 100 --y 200
aux4 computer mouse drag --x 100 --y 200 --toX 300 --toY 200
aux4 computer keyboard type "Hello world"
aux4 computer keyboard shortcut enter
```

## Screenshots, scrolling and clipboard

```bash
aux4 computer screen capture --output screen.png
aux4 computer screen capture --region select --clipboard true
aux4 computer screen capture --region 50,80,640,360 --output area.png --clipboard true
```

Omit `--region` to capture the full display. Use `--region select` to drag a rectangle or press Escape to cancel.
For scripts, pass `--region x,y,width,height` in points from the top left of the chosen display.
The rectangle must fit inside that display. Cropping happens before resizing to `--maxWidth`.
Use regions without `--app` or `--annotate`.

With `--clipboard true`, the command copies the image and returns `"clipboard": true`.
Add `--output` to save the same image as a PNG too. With neither option, the command saves a temporary PNG.
The stop switch blocks clipboard writes.
Linux uses X11 and needs `slop` for drag selection and `xclip` for image clipboard output.

With no target, `mouse scroll` sends a wheel event at the current mouse position without moving the pointer.
It scrolls down by about 200 pixels. Use `--direction up` to reverse it or `--direction down --dy 400` to set the distance.
An explicit direction uses the magnitude of `--dy`. A horizontal-only `--dx` keeps vertical movement at zero.
Pass `--app`, coordinates, or `--mode background` for app-targeted scrolling. Signed `--dy` alone keeps the provider convention. Negative scrolls down on macOS and Linux, positive on Windows.

```bash
aux4 computer mouse scroll
aux4 computer mouse scroll up
aux4 computer mouse scroll --direction down --dy 400
aux4 computer clipboard copy --text "Hello"
aux4 computer clipboard read
```

## Commands

| Command | Description |
|---|---|
| `aux4 computer provider list` | Installed providers, their status (`ok`, `legacy`, `mismatch`, `error`), contract, capabilities |
| `aux4 computer provider info` | The current provider's info: name, contract, platform, version, capabilities, permissions |
| `aux4 computer provider notes` | The current provider's platform notes for agents (markdown) |
| `aux4 computer provider permissions` | Permissions the platform needs and whether each is granted |
| `aux4 computer state` | App, windows, focused element, dialog and a compact control tree with refs |
| `aux4 computer element read` | The full accessibility tree of an app |
| `aux4 computer element find` | Elements whose label or value contains a text |
| `aux4 computer screen capture` | Screenshot of a display or an app's window; `--annotate true` numbers the elements |
| `aux4 computer screen ocr` | Recognize text in an app window, image or the screen; `--format text` prints plain reading-order lines instead of JSON with positions |
| `aux4 computer wait` | Wait until a text or role appears (or disappears) |
| `aux4 computer mouse click` | Click at coordinates |
| `aux4 computer mouse move` | Move the mouse cursor |
| `aux4 computer mouse drag` | Drag from one point to another |
| `aux4 computer keyboard type` | Type text into the focused element |
| `aux4 computer keyboard shortcut` | Press a keyboard shortcut |
| `aux4 computer mouse scroll` | Scroll down under the mouse or target an app |
| `aux4 computer mouse cursor` | The cursor position |
| `aux4 computer screen list` | Displays: index, size, scale, origin |
| `aux4 computer app list` | Running apps |
| `aux4 computer window list` | Visible windows across apps, or all windows of one app with `--app` |
| `aux4 computer app open` | Open an app, file or URL |
| `aux4 computer app focus` | Bring an app to the front |
| `aux4 computer app quit` | Quit an app |
| `aux4 computer app hide` / `app unhide` | Hide or show an app |
| `aux4 computer menu list` | List the menu bar |
| `aux4 computer element click` | Click a control by reference, or by label on Linux |
| `aux4 computer menu click` | Choose a menu item with `--path` |
| `aux4 computer dialog click` | Press a dialog button with `--button` |
| `aux4 computer process list` / `find` / `info` | List processes, search by name or inspect a PID |
| `aux4 computer process start` / `wait` | Launch an executable or wait for a PID to exit |
| `aux4 computer process suspend` / `resume` | Pause or continue one process |
| `aux4 computer process terminate` / `kill` | Request a graceful exit or force a process to exit |
| `aux4 computer element select` | Select text in an element |
| `aux4 computer element set` | Set a value, checkbox or pop-up option |
| `aux4 computer dialog read` | Read the open dialog |
| `aux4 computer window list\|move\|resize\|minimize\|restore\|close\|fullscreen\|raise` | Window control |
| `aux4 computer clipboard copy\|paste\|read` | Clipboard |
| `aux4 computer stop` / `resume` | Turn the shared stop switch on or off |
| `aux4 computer log` | Recent entries of the shared action log |
| `aux4 computer provider conformance` | Run the provider contract conformance suite against a provider |
| `aux4 ai skill computer prompt` | The computer-use method for agents plus the current provider's notes |

Every command except `stop`, `resume` and `log` takes `--provider`. The flags of each
command are those of the provider commands; see `aux4 aux4 man computer <command>`.

### Reading the screen and acting on controls

Agents should omit `--format`. The default keeps the control references and updated state needed to act.
For reading OCR alone, plain text is shorter. CLI callers can request it with `--format text`.

The shared CLI defaults to interactive feedback. Direct platform actions default to JSON. Use `--format interactive` for updated controls.
`aux4 computer state --app Notes` returns compact JSON. Match a label in `elements`, look up its `action` in
`commands`, then substitute the current app, `ref` and requested value. For example, `fill` uses
`aux4 computer element set --app Notes --element 0.2 --value "Meeting"` when the field’s current ref is `0.2`.

After an edit or click, read the updated view in the receipt’s `state`. Check the result and use the new refs.
If `state` is null, read `stateNote` and inspect the app before acting again. Closing or hiding the app skips
the refresh. Use `--format json` for native geometry or the original action receipt.

`aux4 computer screen ocr --app Notes` returns compact matches in reading order. OCR text alone cannot establish
what is clickable. Use `--format text` for plain lines or `--format json` for full match geometry.

### Reading OCR as plain text

To read the recognized lines without coordinates, use `--format text`.

```bash
aux4 computer screen ocr --app Calculator --format text
```

```text
42+75×100
7,542
AC  %  7  8  9  ÷
```

Lines come out in reading order: matches are grouped into rows by vertical position (a few pixels of jitter
between words on the same line don't split it), and each row is sorted left-to-right, items separated by two
spaces. `--format text` never changes what `--text` filters, only how the result is printed — with both given,
only the matching lines are returned, reformatted the same way. An error (timeout, bad `--languages`, etc.) is
unaffected: it's still JSON on stderr with exit code `1`. `--format` is handled by this command, the same for
every provider — see `aux4 aux4 man computer screen ocr`.

## Stop switch and action log

The stop switch and the action log are shared by this package and every provider, so a direct provider call
(`aux4 computer mac mouse click ...`) can't bypass them.

- `aux4 computer stop` creates the `STOP` file in the state directory. While it exists — or while the environment
  variable `AUX4_COMPUTER_STOP=1` is set — every command that sends input or changes state is refused with exit code
  `1` and `"stopped": true`. Read-only commands (`state`, `element find`, file-only `screen capture`, `screen ocr`, `wait`, `menu list`, `dialog read`, `window list`, `clipboard read`...) keep working.
- `aux4 computer resume` removes it.
- `aux4 computer log` shows the most recent entries of `actions.jsonl` — one JSON line per input or state-changing
  action, from any provider: `ts`, `provider`, `command`, `app`, `args` (typed text and values are cut to 16
  characters plus their length), `mode`, `result`, `error`. The file is private to the user (mode `0600`) and rotated
  at 10MB.

| OS | State directory |
|---|---|
| macOS | `~/Library/Application Support/aux4-computer` |
| Linux | `${XDG_STATE_HOME:-~/.local/state}/aux4-computer` |
| Windows | `%LOCALAPPDATA%\aux4-computer` |

On macOS `stop` also turns on the switch of `aux4/computer-mac` releases that predate the shared state directory,
and `log` also reads their log under `~/Library/Logs`.

## AI skill

For a desktop-only executor, use the short guide for window discovery, target selection
and checking whether an edit was saved. This command reads a packaged file and does
not connect to the desktop. Include its output only in sessions that use computer tools.

```bash
aux4 ai skill computer brief
```

For the complete method and current provider notes, run the full skill.

```bash
aux4 ai skill computer prompt
```

Prints the method for agents — state, find, OCR, annotate, act by ref, menu, set, select, wait; background versus
foreground and the fallback; coordinates; stop and log; the silent data-loss warning for background edits — followed
by the current provider's platform notes (`aux4 computer <provider> provider notes`). `--provider` picks another provider's
notes.

To just see what an app currently shows, without wading through a position for every piece of text, use
`aux4 computer screen ocr --app <App> --format text` (see "Reading OCR as plain text" below).

## Playbook

`aux4/computer` provides a `computer` [playbook](https://hub.aux4.io/package/aux4/playbook) context: plain-English
scripts can drive this package through `aux4 playbook execute`, scoped to a block so its verbs never collide with
any other plugin's actions.

```text
on context computer with app "Calculator"
  open "Calculator"
  wait for "0"
  click on "7"
  click on "Add"
  click on "3"
  click on "Equals"
  wait for "10"
  screenshot "result.png"
end of context
```

```bash
aux4 playbook execute script.txt
```

Every step calls the front door `aux4 computer <command>`, never a provider binary directly, so the shared stop
switch and action log always apply.

- `with app "<name>"` on the block sets the default target for every step inside it (`{{app}}`). Omit it and steps
  act on the frontmost app / whole screen (full access) — just like calling `aux4 computer` directly without `--app`.
- `... in {app}` on an individual step overrides the block's app for that line only, e.g. `click on "OK" in "Finder"`.
- Verbs: `open {app}`, `focus {app}`, `quit {app}`, `state`, `find {text}`, `wait for {text}`, `click on {name}`,
  `click at {x} {y}`, `type {text}`, `shortcut {keys}` / `press {keys}`, `scroll down {n}` / `scroll up {n}`,
  `drag from {x} {y} to {x} {y}`, `menu {path}`, `dialog` / `press {button} dialog button`, `screenshot [{file}]`,
  `ocr [{text}]`, `clipboard copy` / `clipboard paste {text}` / `clipboard read`.
- `click on {name}` has no direct equivalent on `mouse click` (which takes coordinates), so it
  resolves the label to coordinates with `element find` first.

The action file (`package/actions/computer.yaml`) declares a top-level `context: computer` key, so it is never
registered globally — it only loads (once, lazily, cached for the run) when a script enters an `on context computer`
block. See the `aux4/playbook` README's "Context Blocks" section for the full block syntax (nesting, nested
settings, nested errors).

Every step's `--app` is passed via `aux4/playbook`'s `param(app)`, so it uses aux4-core-style escaping and is omitted
entirely (not passed as an empty string) when neither `with app` nor `in {app}` set one. An app/element/text value
containing an apostrophe, spaces, or shell-special characters (`$(...)`, backticks, quotes) arrives at the target
command exactly as typed. See the `aux4/playbook` README's "Escaped Parameters: value() / param()" section.

### Playbook feedback and observation

```text
on context computer with app "Editor" with feedback "changes" with stable "300ms"
  wait for focus
  type "Hello"
  verify text "Hello"
  watch changes for 2s
end of context
```

Use `with feedback "changes"` to see differences after an action. The optional `with stable` setting lets the view settle before feedback. Use `wait until stable for 300ms` for a separate wait, or `wait for change then stable for 300ms` when the transition is still ahead.

Playbook buffers each step by default. Use `aux4 playbook execute steps.txt --stream true` for live JSON Lines. Named sessions can share observations between steps. Key and button gestures operate on the active desktop regardless of the block app.

See the [computer action reference](man/playbook_actions__computer.md) for conditions, session lifetime, region watches, held inputs and timed drag paths.

## Provider contract

A provider is a package (`aux4/computer-<os>`) that adds `aux4 computer <provider> <command>` for the whole command
surface above plus:

- `aux4 computer <provider> provider info` — `{"provider":"linux","contract":2,"platform":"linux/amd64","version":"x.y.z","capabilities":{...},"permissions":{...}}`
- `aux4 computer <provider> provider notes` — markdown platform notes for agents.

It follows the same JSON shapes, `--mode auto|background|foreground` semantics, coordinates, stop switch and action
log, and honours the test switches below. `aux4/computer-mac` is the reference implementation. This package
implements contract version `2`.

## Conformance suite

The suite checks a provider against the contract without sending any real input: `provider info` fields and contract version,
`provider permissions` / `screen list` / `mouse cursor` / `app list` / `window list` shapes, argument validation and the JSON error shape,
dry-run background/foreground decisions, the shared stop switch, and the action log line shape. It runs on any OS.

With the provider installed (or from its `package/` directory, so the working copy's `.aux4` is used without
installing it):

```bash
aux4 aux4 pkger install aux4/computer aux4/test
aux4 computer provider conformance --provider linux
```

`aux4 computer provider conformance` copies the suite into `.aux4-computer-conformance/` under `--dir` (default: the current
directory), runs `aux4 test run` there with `AUX4_COMPUTER_PROVIDER` set, removes the copy and exits with the test
result. It refuses a provider whose `provider info` doesn't report contract `2`, since the suite relies on the test switches to
stay headless.

In a provider's GitHub workflow, add a step after the `aux4/action@v1` test step — that step already installed aux4
(on `PATH` for later steps), `aux4/test`, the provider and its dependency `aux4/computer`:

```yaml
- name: Test
  uses: aux4/action@v1
  with:
    command: test

- name: Conformance
  run: aux4 computer provider conformance --provider linux
```

## Environment variables

| Variable | Effect |
|---|---|
| `AUX4_COMPUTER_PROVIDER` | Provider to use instead of the one for this OS (same as `--provider`) |
| `AUX4_COMPUTER_STOP=1` | Stop switch for the processes that see it |
| `AUX4_COMPUTER_STATE_DIR` | Use this directory for the `STOP` file and `actions.jsonl` instead of the per-OS one |
| `AUX4_COMPUTER_DRY_RUN=1` | Providers decide how an action would run without sending it (test switch) |
| `AUX4_COMPUTER_DENY_PERMISSIONS=1` | Providers behave as if no permission were granted (test switch) |
| `AUX4_COMPUTER_SIMULATE_BACKGROUND=unavailable` | Providers behave as if the background path were unavailable (test switch) |

## Development notes

The command surface is declared in `package/.aux4` (each command lists the provider's flags with empty defaults, so
`params()` passes on only the flags that were given and `--help` documents them); a small Go helper,
`aux4-computer`, does the rest. A helper rather than pure DSL because the core must: work the same on Windows (no
POSIX tools to test files, compute per-OS state paths or set file modes), parse provider `provider info` JSON to check the
contract version, build the `provider list` and `log` JSON, check the stop switch, and run the provider with an explicit
argv — `--name=value` pairs, no shell — so no flag value can be re-interpreted on the way. It cross-compiles to the
usual 8 platform/arch targets.

```bash
aux4 build            # all platforms into package/dist
go build -o package/aux4-computer . && go test ./...
cd package && aux4 test run --dir test
```

### Local desktop tests

On Linux, build this package and the matching provider, then run `bash test/desktop-linux.sh ../computer-linux/package` from the core repository. The script starts its own Xvfb server, loads the two local builds and uses temporary state. Install Xvfb, xclip, xinput, stdbuf and jq first.

## License

Apache-2.0. See [LICENSE](./LICENSE).
