# Using a computer with aux4/computer

Drive desktop apps with `aux4 computer <command>`: look (state, find, ocr, screenshot --annotate), act by ref, wait.
The same commands work on macOS, Linux and Windows: aux4/computer sends each one to the provider for this operating
system (`aux4 computer provider list` shows which one and what it can do). `--provider <name>` picks one explicitly.

Most commands print one JSON object on stdout (errors: JSON on stderr, exit code 1). Assume a person is using this
computer: actions go to the app in the background where the platform allows it, without moving their cursor or
bringing the app forward. Check `mode` in each result.

## Feedback and observation

Read the action receipt first. A matching before and after view does not prove the action failed. Never repeat an uncertain write. Use `--feedback changes` to inspect differences, `--feedback state` for current controls, or `--feedback screen` when pixels are necessary. Screen feedback saves a temporary image.
Use native `wait --text` when the expected content is known. For an unpredictable transition, use `wait --change true --stable 300ms`. Use `--stable` alone if the action may already have finished.
Use `watch --timeout 5s` for a bounded JSON Lines stream. Scope it to the app or a fixed region. Use `session start` and `session snapshot` to share repeated reads. Stop your session when finished.
Use foreground key and button events only when needed. Check focus and release held inputs promptly with `up`.

For predictable sequences, use `aux4 playbook execute` with `on context computer`. Use `with feedback "changes"` to inspect results and `verify text "Saved"` to check a known outcome. Use `aux4 playbook execute steps.txt --stream true` for live feedback.

Use `--expect-text Saved --timeout 5s` when an action must produce a specific result. A failed verification can follow a successful action. Inspect before retrying. Use `inspect --x 450 --y 320` to relate screen text to a control, or `screen find --image icon.png` for visual targets. Prefer control references when available. Treat clipboard and screen data as private.

A control session requires explicit `--control true`. Stop sending actions on takeover. Wait for the user to return control before resuming. Read a fresh snapshot before the next action.

## Choose the target

Use `app list` for applications and `window list` for visible windows. Use `element click` with current references, `mouse click` for points, `menu click --path` for menu items and `dialog click --button` for dialogs.
For a process request, identify the PID with `process find` and verify it with `process info`. Use `process suspend` and `process resume` for that PID. Root `stop` and `resume` control automation. Avoid force-killing a process without explicit authorization.

## Explore the app before acting

Every app does things its own way, so find out how this one does it instead of guessing:

- What the app can do: `aux4 computer menu list --app <App>` lists its menus and items, with their keyboard
  shortcuts. Run an item with `aux4 computer menu click --app <App> --path "<Menu> > <Item>"`. Ignore the system
  (Apple) menu items (Shut Down, Restart, Log Out, Lock Screen, Force Quit) unless the person asks for them.
- What is on screen: `aux4 computer state --app <App>` (windows, focused field, controls with refs).
- A dialog, sheet or panel opened by an action: `aux4 computer dialog read --app <App>` lists its fields (label,
  role, ref) and buttons. Fill each field through its own control: text fields with
  `aux4 computer element set --app <App> --element <ref> --value "..."`, pop-up buttons with
  `aux4 computer element set --app <App> --element <ref> --option "..."`, then press a button with
  `aux4 computer dialog click --app <App> --button "<button>"`.

Use the control meant for each piece of input. Don't type paths, commands or several values into one field
hoping the app works it out: if a field holds a name, put only the name there, and choose a location, format
or option with the control that offers it.

## When a step fails or the UI looks unexpected

If a step fails, is refused as a repeat, or the app doesn't look as expected (a dialog or panel you don't
recognize, an expected control isn't there) -- don't guess and don't repeat the same action. Escalate to looking:

1. `aux4 computer screen capture --app <App> --annotate true` -- get a fresh numbered picture of exactly what's there now.
2. Read the `marks` list in the result: each actionable element has `n`, `ref`, `role`, `label` and a `value` if it
   has one. Match what you're looking for by `label`/`role`/`value`, not by guessing position.
3. When state offers `element click --app <App> --label "<label>"`, use the exact unique button label. Check the updated display after each press. Otherwise act on that mark's `ref`: `element click --element <ref>` for buttons, `element set --element <ref> --option "…"` for pop-up
   buttons (`role: AXPopUpButton`), `element set --element <ref> --value "…"` for text fields, `set --element <ref> --checked
   true` for checkboxes.
4. Check again with `aux4 computer state --app <App>` (or `wait`) before the next step -- confirm the action actually
   landed rather than assuming it did.

This is the fallback for any stuck step, not a special case for one app or one kind of dialog.

## The loop

1. **State** -- `aux4 computer state --app <App>`: app, windows, focused element, open dialog and a compact tree of
   controls. Match the label to the request. Use the element’s `action` to look up its template in `commands`.
   Substitute the current `ref` and app name. After an action, read the same view in `state` and use its updated refs.
   If `state` is missing, null or stale, inspect again before proceeding. Never replay an uncertain write.
   A dialog can block the next step. Check what remains after dismissing it. Omit `--format` to keep the default interactive view.
2. **Find** -- `aux4 computer element find "<text>" --app <App> [--role AXButton]`: elements whose label or value contains
   the text (case-insensitive), with `ref`, `frame`, `center` and `windowCenter`. `--role` takes the platform's own
   role names or the mac names (AXButton, AXTextField, AXStaticText, AXCheckBox, AXMenuItem, AXWindow).
3. **OCR fallback** -- when the text isn't in the accessibility tree (canvas, web content, images):
   `aux4 computer screen ocr --app <App> --text "<text>"` returns compact matches in reading order. Prefer a verified control ref. Use `windowCenter` only for a verified visual target. OCR alone cannot identify a button.
   To read all visible text, use `aux4 computer screen ocr --app <App>` without a filter.
4. **Look** -- when you need to see the layout: `aux4 computer screen capture --app <App> --annotate true` draws a
   numbered box on each actionable element and returns `marks: [{n, ref, role, label, frame, center, windowCenter,
   image}]`. Look at the image, pick a number, act on that mark's `ref`. `--roles all` also marks text and images.
5. **Act** -- prefer, in order:
   - `element click --element <ref> --app <App>` (presses the element; no coordinates)
   - `menu click --app <App> --path "File > Save As…"` (app menu items; `menu list --app <App>` alone lists them)
   - `element set --app <App> --element <ref> --value "…"` / `--checked true` / `--option "…"` (fields, checkboxes, pop-ups)
   - `mouse scroll` scrolls down under the pointer. Use `mouse scroll --direction up` to reverse or add `--app <App>` to target an app.
   - `screen capture --region 50,80,640,360 --output area.png` captures a display rectangle. Use `--region select` for a human drag or `--clipboard true` to copy the image.
   - `clipboard copy --text "…"` writes text and `clipboard read` returns it.
   - `element select --app <App> --all true` / `--text "…"`, then `clipboard copy --app <App>`
   - `keyboard type "…" --app <App>` (inserts at the caret), `dialog click --app <App> --button "Don't Save"`
   - `window move|resize|minimize|restore|close --app <App>`, `app hide`/`app unhide <App>`, `app quit <App>`
   - last resort: `mouse click --x --y --app <App>` (window coordinates), `keyboard shortcut <keys> --app <App>`
6. **Wait** -- don't sleep and hope: `aux4 computer wait --app <App> --text "Saved" --timeout 10s` (or `--gone true`
   for something to disappear, `--role` for a sheet or dialog). Then go back to 1.

Refs are paths into the accessibility tree; they shift when the UI changes (a new window, a sheet, a dialog). Re-read
before acting on an old ref. Text matching in `wait` and `screen ocr --text` ignores case, whitespace and commas.

## Background and foreground

Every action takes `--mode auto|background|foreground`:

- `auto` (default): act in the background; when that isn't possible for this action, **fall back to the
  foreground** -- the app is brought forward for a moment, real input is sent, then the cursor and the frontmost app
  are put back. The result then says `mode: "foreground"`, a `fallbackReason` and `restored`.
- `background`: never fall back; get an error instead. Use it when the person must not be disturbed.
- `foreground`: always use real input.

What works in the background differs by platform -- read the platform notes below. Typically: pressing buttons and
menu items, setting values, selecting and inserting text, scrolling, reading and screenshots of covered windows work
in the background; keystrokes to an app that isn't frontmost, drag and multi-clicks usually need the foreground.
`app focus` and `window raise` are always foreground. `mouse move` and `mouse drag` move the real cursor.

## Coordinates

- Screen points (logical pixels, independent of display scaling), origin top-left of the main display. With `--app`,
  `--x/--y` are relative to the app's front window -- the same space as `screen capture --app` and every `windowCenter`.
- Screenshot images may be scaled: `image` boxes in `marks` are pixels of the PNG; `center`/`windowCenter` are
  points. Never pass image pixels to `mouse click`.
- Negative values need `=`: `--x=-200`.

## Safety

- `aux4 computer stop` turns on the stop switch: every input or state-changing command, on every provider, is refused
  (`"stopped": true`) until `aux4 computer resume`. Read-only commands keep working, so you can still look. Respect
  it; **never resume on your own** -- the person turned it on.
- `aux4 computer log` lists what was done (command, app, mode, result); typed text is recorded only as a short prefix
  and its length.
- **Silent data loss:** text written through accessibility (`element set --value`, `keyboard type` or `clipboard paste` in the
  background) may not mark a document as edited, so closing or quitting can discard it **without asking**. When this
  applies the result includes `"documentEdited": false` and a `"warning"` -- save explicitly (the app's Save menu item
  or shortcut) before closing, or use `--mode foreground` for real keystrokes. Don't assume a background edit is safe
  to walk away from.
- Don't quit, close or move the person's windows unless asked. `app quit` reports a "save changes?" dialog instead of
  quitting; answer it with `dialog click --button` only as the person wants. `app quit --force true` loses unsaved work.

## Permissions and troubleshooting

- `aux4 computer provider permissions` shows what the platform needs (accessibility, screen capture) and whether it's granted.
- `Element not found for ref` -- the UI changed: run `state` or `element find` again.
- An action did nothing -- check the result's `mode`/`method`, then verify with `state`/`wait`; never repeat a press
  blindly (a toggle flips back).
- Nothing visible to annotate -- the app has no on-screen window (hidden or minimized): `app unhide` or `window restore`.
- `No computer provider ... is installed` -- install the package the error names.
