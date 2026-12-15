# playbook actions computer

Verifies the `computer` playbook context (`package/actions/computer.yaml`): every action calls the front door
`aux4 computer <command>`, `with app` scopes the default target, a per-step `in {app}` wins, and `click on {name}`
resolves through `find`. Dispatches to a fake provider (via `AUX4_COMPUTER_PROVIDER`) so nothing real is driven.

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
            "text": "Fake provider that echoes what it receives"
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
          "name": "app",
          "execute": [
            "profile:computer:fake:app"
          ],
          "help": {
            "text": "List and control applications"
          }
        },
        {
          "name": "wait",
          "execute": [
            "printf 'wait text=%s app=%s\\n' values(text, app)"
          ],
          "help": {
            "text": "Echo a wait",
            "variables": [
              {
                "name": "text",
                "text": "text",
                "default": ""
              },
              {
                "name": "app",
                "text": "app",
                "default": ""
              }
            ]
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
          "name": "mouse",
          "execute": [
            "profile:computer:fake:mouse"
          ],
          "help": {
            "text": "Click, move, drag, scroll or read the pointer position"
          }
        },
        {
          "name": "state",
          "execute": [
            "printf '{\"app\":{\"name\":\"%s\",\"frontmost\":true},\"elements\":[{\"ref\":\"0.3\",\"role\":\"Edit\",\"enabled\":true,\"value\":\"Ready\"}],\"dialog\":null}\\n' values(app)"
          ],
          "help": {
            "text": "Simulated state",
            "variables": [
              {
                "name": "app",
                "text": "app",
                "default": ""
              }
            ]
          }
        },
        {
          "name": "keyboard",
          "execute": [
            "profile:computer:fake:keyboard"
          ]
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
      "name": "computer:fake:app",
      "commands": [
        {
          "name": "open",
          "execute": [
            "printf 'open app=%s\\n' values(app)"
          ],
          "help": {
            "text": "Echo an open",
            "variables": [
              {
                "name": "app",
                "text": "app",
                "default": ""
              }
            ]
          }
        }
      ]
    },
    {
      "name": "computer:fake:element",
      "commands": [
        {
          "name": "find",
          "execute": [
            "if [ \"$AUX4_COMPUTER_TEST_EMPTY\" = \"1\" ]; then echo '{\"matches\":[]}'; else printf '{\"matches\":[{\"label\":\"%s\",\"center\":{\"x\":500,\"y\":600},\"windowCenter\":{\"x\":34,\"y\":211},\"frame\":{\"width\":48,\"height\":48}}]}\\n' values(text); fi"
          ],
          "help": {
            "text": "Echo one matching element, or none when AUX4_COMPUTER_TEST_EMPTY=1",
            "variables": [
              {
                "name": "text",
                "text": "text",
                "default": ""
              },
              {
                "name": "app",
                "text": "app",
                "default": ""
              }
            ]
          }
        },
        {
          "name": "click",
          "execute": [
            "printf 'click x=%s y=%s app=%s\\n' values(x, y, app)"
          ],
          "help": {
            "text": "Echo a click",
            "variables": [
              {
                "name": "x",
                "text": "x",
                "default": ""
              },
              {
                "name": "y",
                "text": "y",
                "default": ""
              },
              {
                "name": "app",
                "text": "app",
                "default": ""
              }
            ]
          }
        }
      ]
    },
    {
      "name": "computer:fake:mouse",
      "commands": [
        {
          "name": "click",
          "execute": [
            "printf 'click x=%s y=%s app=%s\\n' values(x, y, app)"
          ],
          "help": {
            "text": "Echo a click",
            "variables": [
              {
                "name": "x",
                "text": "x",
                "default": ""
              },
              {
                "name": "y",
                "text": "y",
                "default": ""
              },
              {
                "name": "app",
                "text": "app",
                "default": ""
              }
            ]
          }
        }
      ]
    },
    {
      "name": "computer:fake:keyboard",
      "commands": [
        {
          "name": "type",
          "execute": [
            "printf '{\"typed\":\"%s\",\"app\":\"%s\"}\\n' values(text, app)"
          ],
          "help": {
            "text": "Simulated type",
            "variables": [
              {
                "name": "text",
                "text": "text",
                "default": ""
              },
              {
                "name": "app",
                "text": "app",
                "default": ""
              }
            ]
          }
        }
      ]
    }
  ]
}
```

## with app

### open and click target the block's app, using find's window-relative coordinates

```file:with-app.txt
on context computer with app "Calculator"
  open "Calculator"
  wait for "0"
  click on "7"
end of context
```

```execute
AUX4_COMPUTER_PROVIDER=fake aux4 playbook execute with-app.txt
```

```expect
open app=Calculator
wait text=0 app=Calculator
click x=34 y=211 app=Calculator
```

## without app

### no "with app" clause leaves app empty and uses find's screen-absolute coordinates

```file:no-app.txt
on context computer
  click on "7"
end of context
```

```execute
AUX4_COMPUTER_PROVIDER=fake aux4 playbook execute no-app.txt
```

```expect
click x=500 y=600 app=
```

## per-step override

### "in {app}" on a single step wins over the block's app for that line only

```file:override.txt
on context computer with app "Calculator"
  click on "7"
  click on "OK" in "Finder"
  click on "8"
end of context
```

```execute
AUX4_COMPUTER_PROVIDER=fake aux4 playbook execute override.txt
```

```expect
click x=34 y=211 app=Calculator
click x=34 y=211 app=Finder
click x=34 y=211 app=Calculator
```

## no element found

### "click on" fails clearly when find returns no match

```file:nomatch.txt
on context computer with app "Calculator"
  click on "Nope"
end of context
```

```execute
AUX4_COMPUTER_PROVIDER=fake AUX4_COMPUTER_TEST_EMPTY=1 aux4 playbook execute nomatch.txt; echo "exit=$?"
```

```expect:partial
exit=1
```

```error:partial
No element matching 'Nope' found
```

## observation

### should honor app overrides and distinguish a dialog condition from literal text

```file:observe.txt
on context computer with app "Editor" with timeout "2s" with interval "25ms"
  wait until stable for 50ms
  wait for focus in "Other App"
  wait for dialog to disappear
  wait for element "0.3" to be enabled
  wait for element "0.3" to have value "Ready"
  wait for "dialog"
  verify text "Ready"
end of context
```

```execute
AUX4_COMPUTER_PROVIDER=fake aux4 playbook execute observe.txt | jq -Rr '(fromjson? | .state.app.name + (if .stable then " stable" else "" end)) // .'
```

```expect
Editor stable
Other App
Editor
Editor
Editor
wait text=dialog app=Editor
wait text=Ready app=Editor
```

### should scope feedback to the block and retain the original action receipt

```file:feedback.txt
on context computer with app "Editor" with feedback "changes" with stable "40ms"
  type "hello" in "Other App"
end of context
on context computer with app "Editor" with feedback "none"
  type "world"
end of context
```

```execute
AUX4_COMPUTER_PROVIDER=fake aux4 playbook execute feedback.txt | jq -cS .
```

```expect
{"app":"Other App","changed":false,"changes":[],"stable":true,"typed":"hello"}
{"app":"Editor","typed":"world"}
```

### should read a named session without passing the block app to its consumers

```file:session.txt
on context computer with app "Editor" with interval "100ms" with lifetime "15s" with timeout "3s"
  start session "editor"
  wait for session "editor" to be stable for 50ms
  snapshot session "editor"
  watch session "editor" for 150ms
  pause session "editor"
  resume session "editor"
  session info "editor"
  stop session "editor"
end of context
```

```execute
export AUX4_COMPUTER_STATE_DIR="$PWD/playbook-state" AUX4_COMPUTER_PROVIDER=fake
trap 'aux4 computer session stop editor >/dev/null 2>&1 || true' EXIT
aux4 playbook execute session.txt | jq -sc '[length, .[0].target.app, .[1].stable, .[2].state.elements[0].value, .[3].paused, .[4].paused, .[5].name, .[6].paused]'
```

```expect
[7,"Editor",true,"Ready",true,false,"editor",true]
```

## foreground input

### should preserve the gesture order and duration in dry runs

```file:gestures.txt
on context computer
  press key "enter"
  key down "shift"
  hold key "space" for 150ms
  key up "shift"
  hover at -10 20
  mouse down "left"
  move mouse to 25 45 over 0.5s
  mouse up "left"
  drag from 1 2 to 3 4 over 1s
  drag along "my path.json" over 300ms
end of context
```

```file:my path.json
[{"x":1,"y":2},{"x":50,"y":65}]
```

```execute
AUX4_COMPUTER_PROVIDER=fake AUX4_COMPUTER_DRY_RUN=1 aux4 playbook execute gestures.txt | jq -sc '[.[].action], [.[2].duration, .[4].to.x, .[6].duration, .[8].to.y, .[9].to.x, all(.[]; .dryRun)]'
```

```expect
["keyboard press","keyboard down","keyboard hold","keyboard up","mouse hover","mouse down","mouse move","mouse up","mouse drag","mouse drag"]
["150ms",-10,"500ms",4,50,true]
```

## Visual guidance and clipboard files

### should route annotations and clipboard writes through the shared dry run

```file:guidance.txt
on context computer
  circle at 100 120 radius 30
  arrow from 10 20 to 100 120
  show text "Click here" at 50 60
  clipboard from file "example.png"
end of context
```

```execute
AUX4_COMPUTER_PROVIDER=fake AUX4_COMPUTER_DRY_RUN=1 aux4 playbook execute guidance.txt | jq -sc '[.[].action]'
```

```expect
["overlay circle","overlay arrow","overlay text","clipboard write"]
```
