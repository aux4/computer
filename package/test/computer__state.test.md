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
            "echo '{\"app\":\"Book\",\"clicked\":\"0.3\"}'"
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
{"app":"Book","clicked":"0.3","state":{"commands":{},"elements":[]}}
```

### should keep only the receipt with explicit json

```execute
aux4 computer element click --provider fake --app Book --element 0.3 --format json
```

```expect
{"app":"Book","clicked":"0.3"}
```
