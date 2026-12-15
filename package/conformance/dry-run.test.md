# conformance: dry-run decisions

AUX4_COMPUTER_DRY_RUN=1 decides how an action would run (background or foreground) without sending anything.
AUX4_COMPUTER_SIMULATE_BACKGROUND=unavailable makes the background path unavailable.

## click

### should report a dry run with a mode

```execute
AUX4_COMPUTER_DRY_RUN=1 aux4 computer "$AUX4_COMPUTER_PROVIDER" mouse click --x 100 --y 200 | jq -c '{dryRun, x, y, mode: (.mode | IN("background", "foreground"))}'
```

```expect
{"dryRun":true,"x":100,"y":200,"mode":true}
```

### should use real input with --mode foreground, without a fallback reason

```execute
AUX4_COMPUTER_DRY_RUN=1 aux4 computer "$AUX4_COMPUTER_PROVIDER" mouse click --x 100 --y 200 --mode foreground | jq -c '{dryRun, mode, fallbackReason}'
```

```expect
{"dryRun":true,"mode":"foreground","fallbackReason":null}
```

### should fall back to the foreground with a reason when the background is unavailable

```execute
AUX4_COMPUTER_DRY_RUN=1 AUX4_COMPUTER_SIMULATE_BACKGROUND=unavailable aux4 computer "$AUX4_COMPUTER_PROVIDER" mouse click --x 100 --y 200 | jq -c '{dryRun, mode, fallbackReason: (.fallbackReason | type)}'
```

```expect
{"dryRun":true,"mode":"foreground","fallbackReason":"string"}
```

### should refuse to fall back with --mode background

```execute
AUX4_COMPUTER_DRY_RUN=1 AUX4_COMPUTER_SIMULATE_BACKGROUND=unavailable aux4 computer "$AUX4_COMPUTER_PROVIDER" mouse click --x 100 --y 200 --mode background 2>&1 >/dev/null | tail -1 | jq -c '{error: (.error | type)}'; AUX4_COMPUTER_DRY_RUN=1 AUX4_COMPUTER_SIMULATE_BACKGROUND=unavailable aux4 computer "$AUX4_COMPUTER_PROVIDER" mouse click --x 100 --y 200 --mode background 2>/dev/null; echo "exit=$?"
```

```expect
{"error":"string"}
exit=1
```

## move

### should always use the foreground (it moves the real cursor)

```execute
AUX4_COMPUTER_DRY_RUN=1 aux4 computer "$AUX4_COMPUTER_PROVIDER" mouse move --x 10 --y 20 | jq -r .mode
```

```expect
foreground
```

## grouped actions

### should route clicks on controls, menu items and dialog buttons separately

```execute
export AUX4_COMPUTER_DRY_RUN=1; aux4 computer "$AUX4_COMPUTER_PROVIDER" element click --app Demo --element 0.3 | jq .dryRun; aux4 computer "$AUX4_COMPUTER_PROVIDER" menu click --app Demo --path "File > Save" | jq .dryRun; aux4 computer "$AUX4_COMPUTER_PROVIDER" dialog click --app Demo --button Cancel | jq .dryRun
```

```expect
true
true
true
```

### should forward process arguments to the shared runtime

```execute
AUX4_COMPUTER_DRY_RUN=1 aux4 computer "$AUX4_COMPUTER_PROVIDER" process start --command demo --args '["two words"]' | jq -c '{dryRun,command}'
```

```expect
{"dryRun":true,"command":"demo"}
```

## foreground controls and observation

### should support a timed hold and button events without touching the desktop

```execute
export AUX4_COMPUTER_DRY_RUN=1
aux4 computer "$AUX4_COMPUTER_PROVIDER" keyboard hold shift --duration 220ms | jq -c '{action,key,duration,dryRun}'
aux4 computer "$AUX4_COMPUTER_PROVIDER" mouse down --button right | jq -c '{action,button,dryRun}'
aux4 computer "$AUX4_COMPUTER_PROVIDER" mouse up --button right | jq -c '{action,button,dryRun}'
```

```expect
{"action":"keyboard hold","key":"shift","duration":"220ms","dryRun":true}
{"action":"mouse down","button":"right","dryRun":true}
{"action":"mouse up","button":"right","dryRun":true}
```

### should forward extended waits to the shared observer

```execute
aux4 computer "$AUX4_COMPUTER_PROVIDER" wait --stable invalid 2>&1 | jq -r '.error | contains("--stable")'
```

```expect
true
```

### should keep dry runs free of observation side effects

```execute
AUX4_COMPUTER_DRY_RUN=1 aux4 computer "$AUX4_COMPUTER_PROVIDER" mouse click --x 5 --y 7 --feedback changes | jq -c '{dryRun,changed,state}'
```

```expect
{"dryRun":true,"changed":null,"state":null}
```

### should route native element actions without reporting a verified dry run

```execute
export AUX4_COMPUTER_DRY_RUN=1
for action in focus invoke expand collapse; do
  aux4 computer "$AUX4_COMPUTER_PROVIDER" element "$action" --element 0.3 --expect-text Saved --timeout 1s
done | jq -sc '[length, all(.[]; .dryRun and .executed == false and .verified == false)]'
```

```expect
[4,true]
```
