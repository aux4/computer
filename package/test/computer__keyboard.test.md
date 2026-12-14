# computer keyboard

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
          "name": "keyboard",
          "execute": [
            "profile:computer:fake:keyboard"
          ],
          "help": {
            "text": "Type text or press keys and shortcuts"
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
      "name": "computer:fake:keyboard",
      "commands": [
        {
          "name": "type",
          "execute": [
            "printf 'type %s\\n' values(text)"
          ],
          "help": {
            "text": "type",
            "variables": [
              {
                "name": "text",
                "text": "text",
                "default": ""
              }
            ]
          }
        },
        {
          "name": "shortcut",
          "execute": [
            "printf 'shortcut %s\\n' values(keys)"
          ],
          "help": {
            "text": "shortcut",
            "variables": [
              {
                "name": "keys",
                "text": "keys",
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

## should dispatch type through the existing provider command

```execute
aux4 computer keyboard type --provider fake "Hello world"
```

```expect
type Hello world
```

## should dispatch shortcut through the existing provider command

```execute
aux4 computer keyboard shortcut --provider fake enter
```

```expect
shortcut enter
```

## should enforce the shared stop switch

```execute
AUX4_COMPUTER_STATE_DIR=$PWD/state AUX4_COMPUTER_STOP=1 aux4 computer keyboard type --provider fake "Hello world" 2>&1 | jq .stopped
```

```expect
true
```
