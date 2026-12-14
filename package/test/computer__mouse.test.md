# computer mouse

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
          ]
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
        }
      ]
    },
    {
      "name": "computer:fake:provider",
      "commands": [
        {
          "name": "info",
          "execute": [
            "echo '{\"provider\":\"fake\",\"contract\":2,\"capabilities\":{}}'"
          ]
        }
      ]
    },
    {
      "name": "computer:fake:mouse",
      "commands": [
        {
          "name": "scroll",
          "execute": [
            "printf 'scroll %s\\n' values(direction)"
          ],
          "help": {
            "text": "scroll",
            "variables": [
              {
                "name": "direction",
                "text": "direction",
                "default": ""
              }
            ]
          }
        },
        {
          "name": "click",
          "execute": [
            "printf 'click %s %s\\n' values(x, y)"
          ],
          "help": {
            "text": "click",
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
              }
            ]
          }
        },
        {
          "name": "cursor",
          "execute": [
            "printf 'cursor\\n'"
          ],
          "help": {
            "text": "cursor",
            "variables": []
          }
        }
      ]
    },
    {
      "name": "computer:fake:element",
      "commands": [
        {
          "name": "click",
          "execute": [
            "printf 'click %s %s\\n' values(x, y)"
          ],
          "help": {
            "text": "click",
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
              }
            ]
          }
        }
      ]
    }
  ]
}
```

```afterAll
rm -rf state
```

## should dispatch scroll through the existing provider command

```execute
aux4 computer mouse scroll --provider fake up
```

```expect
scroll up
```

## should dispatch click through the existing provider command

```execute
aux4 computer mouse click --provider fake --x 100 --y 200
```

```expect
click 100 200
```

## should dispatch cursor through the existing provider command

```execute
aux4 computer mouse cursor --provider fake
```

```expect
cursor
```

## should enforce the shared stop switch

```execute
AUX4_COMPUTER_STATE_DIR=$PWD/state AUX4_COMPUTER_STOP=1 aux4 computer mouse scroll --provider fake up 2>&1 | jq .stopped
```

```expect
true
```
