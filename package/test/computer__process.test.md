# computer process

## inspecting local processes

### should include at least one process with a positive PID

```execute
aux4 computer process list | jq 'any(.processes[]; .pid > 0)'
```

```expect
true
```

### should reject PID zero

```execute
aux4 computer process info --pid 0 2>&1 | jq -r .error
```

```expect
--pid must be a positive integer
```

## starting an executable

### should validate arguments without launching anything

```execute
AUX4_COMPUTER_DRY_RUN=1 aux4 computer process start --command demo --args '["one two","three"]' | jq -c '{dryRun,command}'
```

```expect
{"dryRun":true,"command":"demo"}
```

### should require strings in the argument array

```execute
AUX4_COMPUTER_DRY_RUN=1 aux4 computer process start --command demo --args '[1]' 2>&1 | jq -r .error
```

```expect
--args must be a JSON array of strings
```

### should block all changes when stopped

```execute
export AUX4_COMPUTER_STOP=1 AUX4_COMPUTER_DRY_RUN=1 AUX4_COMPUTER_STATE_DIR=$PWD/process-state; for op in suspend resume terminate kill; do aux4 computer process "$op" --pid 2147483647 2>&1 | jq .stopped; done
```

```expect
true
true
true
true
```
