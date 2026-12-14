# Compact computer skill

## Provides a short guide without invoking the provider

```execute
AUX4_COMPUTER_PROVIDER=missing aux4 ai skill computer brief | awk 'length($0) {n+=length($0)} /computer window list/ && /computer state/ && /computer mouse/ && /computer keyboard/ && /ambiguous/ && /Save action/ && /confirmation/ {ok=1} END {print (ok && n < 600 ? "ok" : "invalid")}'
```

```expect
ok
```
