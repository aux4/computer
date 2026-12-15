#### Description

Prints the `computer` [aux4/playbook](https://hub.aux4.io/package/aux4/playbook) action definitions: plain-English
verbs that drive this package's computer-use commands from a playbook script. This command is `private` — it is
hidden from `aux4 playbook actions --help` and from the engine's default global-load discovery — because the
action file declares a top-level `context: computer` key, which makes it **context-bound**: it is never registered
globally, only loaded lazily (and cached for the run) the first time a script enters a matching `on context
computer` block. Calling it directly still works, exactly as `aux4 playbook execute` does internally.

Every action it defines calls the front door `aux4 computer <command>` (never a provider binary directly), so the
shared stop switch and action log always apply.

- `open {app}`, `focus {app}`, `quit {app}` — app lifecycle.
- `state`, `find {text}`, `wait for {text}` — reading the UI.
- `click on {name}`, `click at {x} {y}`, `type {text}`, `shortcut {keys}` / `press {keys}`, `scroll down {n}` /
  `scroll up {n}`, `drag from {x} {y} to {x} {y}` — input.
- `menu {path}`, `dialog`, `press {button} dialog button` — menus and dialogs.
- `screenshot [{file}]`, `ocr [{text}]` — capture.
- `clipboard copy`, `clipboard paste {text}`, `clipboard read` — clipboard.

Use `with app "Editor"` to select the default app. For app-targeted actions, add `in "Other App"` to override that app for a single line. Without a target, the provider uses the frontmost app or display. Session consumers use their named session's target. Region and foreground gestures use screen coordinates independently of the app setting.

`click on {name}` looks up the label with `element find` and passes coordinates to `mouse click`. It uses `windowCenter` with an app and `center` without one.

#### Wait for an outcome

Put quotes around names, text, references and regions. Write coordinates and durations without quotes. Supported duration examples include `300ms`, `1.5s` and `1m`.

```text
on context computer with app "Editor" with timeout "10s" with interval "250ms"
  wait for focus
  wait until stable for 300ms
  wait for element "0.3" to be enabled
  wait for element "0.3" to have value "Ready"
  verify text "Ready"
end of context
```

Use references from current state. `verify text "Ready"` uses the same text wait as `wait for "Ready"` and fails the sequence on timeout. `wait for dialog` tests whether a dialog is open. `wait for "dialog"` searches for the literal text. Use `wait for dialog to disappear` to wait for dismissal.

- `wait for change` compares the view with the first sample taken by this step.
- `wait for change then stable for 300ms` requires a transition followed by a quiet period. If the change might already have happened, check a specific result or use `wait until stable for 300ms`.
- `wait for element "0.3" to be disabled` checks the other enabled state.
- `wait for change in region "10,20,400,300"` and `wait for region "10,20,400,300" to be stable for 300ms` compare pixels.

#### Configure action feedback

```text
on context computer with app "Editor" with feedback "changes" with stable "300ms"
  type "Hello"
  verify text "Hello"
end of context
```

`with feedback` accepts `auto`, `state`, `changes`, `screen` or `none`. Screen feedback saves a temporary PNG. Use `with stable` only with auto, state or changes. It applies after an action. Wait steps take a separate duration. Separate down and up steps omit both settings to keep the gesture responsive. A successful receipt alone cannot verify the intended result.

#### Watch and share observations

```text
on context computer with app "Editor" with lifetime "5m" with interval "200ms" with limit "10"
  start session "edit"
  wait for session "edit" to be stable for 300ms
  snapshot session "edit"
  watch session "edit" for 2s
  pause session "edit"
  resume session "edit"
  session info "edit"
  stop session "edit"
end of context
```

Use `list sessions` to inspect workers, `wait for change in session "edit"` for a new transition, or `start session "pixels" for region "10,20,400,300"` to observe a region. `with lifetime` sets the session expiry. If the playbook fails before cleanup, stop the worker with `aux4 computer session stop edit` or let it expire.

For one watch, use `watch changes for 2s`, `watch screen for 2s` or `watch region "10,20,400,300" for 2s`. A watch finishes after the duration or the optional event limit. Use `aux4 playbook execute steps.txt --stream true` for live output.

#### Verification and inspection

```text
on context computer with app "Editor" with expectText "Saved" with verifyTimeout "5s"
  inspect element "0.3"
  highlight element "0.3"
  click element "0.3"
end of context
```

Only actions with feedback receive the expectation. Scope it to the relevant step. You can also use `expectRole` or a separate `expectDialog`. Other recipes include `locate image "icon.png"`, `compare images "a.png" and "b.png"`, `clipboard from file "note.txt"`, `watch events for 2s` and `stream screen for 3s`.

#### Foreground gestures

```text
on context computer
  hover at 100 200
  mouse down "left"
  move mouse to 220 250 over 400ms
  mouse up "left"
  key down "shift"
  press key "right"
  key up "shift"
  hold key "space" for 500ms
end of context
```

Check focus first. `press "cmd+s"` uses the existing app-targeted shortcut action. `press key "enter"` sends a single foreground key to the active desktop. Pair down and up promptly. Held inputs release automatically after 15 seconds by default or when automation stops.

Use `drag from 10 20 to 100 200 over 500ms` for timed motion or `drag along "points.json" over 1s` for a path file containing an array such as `[{"x":10,"y":20},{"x":50,"y":80},{"x":100,"y":200}]`.

#### Usage

```bash
aux4 playbook actions computer
```

#### Example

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

```text
{"app":"Calculator","bundleId":"com.apple.calculator","mode":"background","opened":"Calculator","pid":12345}
...
{"app":"Calculator","height":408,"path":"result.png","scale":1,"width":230,...}
```
