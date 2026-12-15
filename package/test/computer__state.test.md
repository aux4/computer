# computer state

```file:.aux4
{
  "profiles": [
    {
      "name": "main",
      "commands": [
        {
          "name": "computer",
          "execute": [
            "profile:computer"
          ]
        }
      ]
    },
    {
      "name": "computer",
      "commands": [
        {
          "name": "fake",
          "execute": [
            "profile:computer:fake"
          ],
          "help": {
            "text": "Fake state provider"
          }
        }
      ]
    },
    {
      "name": "computer:fake",
      "commands": [
        {
          "name": "provider",
          "execute": [
            "profile:computer:fake:provider"
          ],
          "help": {
            "text": "Inspect platform support and run conformance tests"
          }
        },
        {
          "name": "state",
          "execute": [
            "echo '{\"elements\":[]}'"
          ]
        },
        {
          "name": "mouse",
          "execute": [
            "profile:computer:fake:mouse"
          ],
          "help": {
            "text": "Click, move, drag, scroll or read the pointer position"
          }
        },
        {
          "name": "element",
          "execute": [
            "profile:computer:fake:element"
          ],
          "help": {
            "text": "Inspect and interact with accessibility elements"
          }
        },
        {
          "name": "wait",
          "execute": [
            "if(text==Saved) && echo '{\"matches\":[{\"text\":\"Saved\"}]}' || exit 1"
          ],
          "help": {
            "text": "Expected text",
            "variables": [
              {
                "name": "text",
                "default": "",
                "text": "text"
              },
              {
                "name": "app",
                "default": "",
                "text": "app"
              },
              {
                "name": "timeout",
                "default": "",
                "text": "timeout"
              }
            ]
          }
        }
      ]
    },
    {
      "name": "computer:fake:provider",
      "commands": [
        {
          "name": "info",
          "execute": [
            "echo '{\"provider\":\"fake\",\"contract\":2,\"platform\":\"test/none\",\"version\":\"0.0.0\",\"capabilities\":{\"background\":true}}'"
          ]
        }
      ]
    },
    {
      "name": "computer:fake:mouse",
      "commands": [
        {
          "name": "click",
          "execute": [
            "echo '{\"app\":\"Book\",\"clicked\":\"0.3\"}'"
          ]
        }
      ]
    },
    {
      "name": "computer:fake:element",
      "commands": [
        {
          "name": "click",
          "execute": [
            "echo clicked >> clicks && echo '{\"app\":\"Book\",\"clicked\":\"0.3\"}'"
          ]
        }
      ]
    }
  ]
}
```

## Compatibility

### should keep the original JSON shape

```execute
aux4 computer state --provider fake --format json
```

```expect
{"elements":[]}
```

### should return interactive state by default even with no controls

```execute
aux4 computer state --provider fake
```

```expect
{"commands":{},"elements":[]}
```

### should attach a fresh view after a click

```execute
aux4 computer element click --provider fake --app Book --element 0.3
```

```expect
{"app":"Book","changed":false,"changes":[],"clicked":"0.3","state":{"commands":{},"elements":[]}}
```

### should keep only the receipt with explicit json

```execute
aux4 computer element click --provider fake --app Book --element 0.3 --format json
```

```expect
{"app":"Book","clicked":"0.3"}
```

## change detection

### should keep a successful receipt without repeating a click when nothing changes

```execute
aux4 computer element click --provider fake --app Book --element 0.3 --feedback changes
```

```expect
{"app":"Book","changed":false,"changes":[],"clicked":"0.3"}
```

### should return an unchanged stable view

```execute
aux4 computer wait --provider fake --stable 50ms --timeout 2s --interval 25ms | jq -c '{changed,stable,changes}'
```

```expect
{"changed":false,"stable":true,"changes":[]}
```

### should time out when a change never happens

```execute
aux4 computer wait --provider fake --change true --timeout 250ms --interval 25ms 2>&1 | jq -r '.error | contains("timed out")'
```

```expect
true
```

### should emit no events for identical samples

```execute
aux4 computer watch --provider fake --timeout 250ms --interval 25ms | jq -sc length
```

```expect
0
```

### should share a cached observation and discard it when paused

```execute
export AUX4_COMPUTER_STATE_DIR="$PWD/test-session"
trap 'aux4 computer session stop example --provider fake >/dev/null 2>&1 || true' EXIT
aux4 computer session start example --provider fake --interval 100ms --timeout 10s | jq -r .name
aux4 computer wait --session example --provider fake --stable 50ms --timeout 2s --interval 50ms | jq .stable
aux4 computer session snapshot example --provider fake | jq -c .state.elements
aux4 computer session pause example --provider fake | jq .paused
aux4 computer session resume example --provider fake | jq .paused
```

```expect
example
true
[]
true
false
```

### should validate held input without sending it

```execute
export AUX4_COMPUTER_DRY_RUN=1 AUX4_COMPUTER_PROVIDER=fake
aux4 computer keyboard hold shift --duration 200ms | jq -c '{key,duration,dryRun}'
aux4 computer mouse down --button right | jq -c '{button,dryRun}'
aux4 computer mouse hover --x 5 --y 8 | jq -c .to
```

```expect
{"key":"shift","duration":"200ms","dryRun":true}
{"button":"right","dryRun":true}
{"x":5,"y":8}
```

### should separate an executed click from its verified outcome without retrying

```execute
export AUX4_COMPUTER_PROVIDER=fake
: > clicks
aux4 computer element click --element 0.3 --expect-text Saved --timeout 2s | jq -c '[.executed,.verified,.changed,.elapsed>=0]'
if aux4 computer element click --element 0.3 --expect-text Missing --timeout 500ms 2> failure; then exit 1; fi
jq -c '[.executed,.verified,.changed,.elapsed>=0]' failure
awk 'END { print NR }' clicks
```

```expect
[true,true,false,true]
[true,false,false,true]
2
```

### should reject execution in an observation session

```execute
export AUX4_COMPUTER_PROVIDER=fake AUX4_COMPUTER_STATE_DIR="$PWD/view-only"
trap 'aux4 computer session stop reader >/dev/null 2>&1 || true' EXIT
aux4 computer session start reader --timeout 15s >/dev/null
aux4 computer session execute reader --action 'keyboard press' --args '{"key":"enter"}' 2>&1 | jq -r '.error | contains("--control")'
```

```expect
true
```
