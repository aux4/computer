# computer screen capture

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
            "text": "Fake provider"
          }
        },
        {
          "name": "legacy",
          "execute": [
            "profile:computer:legacy"
          ],
          "help": {
            "text": "Fake provider without info"
          }
        },
        {
          "name": "future",
          "execute": [
            "profile:computer:future"
          ],
          "help": {
            "text": "Fake provider speaking contract 3"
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
          "name": "screen",
          "execute": [
            "profile:computer:fake:screen"
          ],
          "help": {
            "text": "List displays, capture images and recognize text"
          }
        },
        {
          "name": "menu",
          "execute": [
            "profile:computer:fake:menu"
          ],
          "help": {
            "text": "List menus or choose an item by path"
          }
        },
        {
          "name": "window",
          "execute": [
            "profile:computer:fake:window"
          ],
          "help": {
            "text": "Windows"
          }
        },
        {
          "name": "clipboard",
          "execute": [
            "profile:computer:fake:clipboard"
          ],
          "help": {
            "text": "Clipboard"
          }
        }
      ]
    },
    {
      "name": "computer:fake:window",
      "commands": [
        {
          "name": "list",
          "execute": [
            "printf 'fake window list app=%s\\n' values(app)"
          ],
          "help": {
            "text": "Echo",
            "variables": [
              {
                "name": "app",
                "text": "app",
                "default": "",
                "arg": true
              }
            ]
          }
        },
        {
          "name": "move",
          "execute": [
            "printf 'fake window move app=%s title=%s x=%s y=%s mode=%s\\n' values(app, title, x, y, mode)"
          ],
          "help": {
            "text": "Echo",
            "variables": [
              {
                "name": "app",
                "text": "app",
                "default": ""
              },
              {
                "name": "title",
                "text": "t",
                "default": ""
              },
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
                "name": "mode",
                "text": "m",
                "default": "auto"
              }
            ]
          }
        },
        {
          "name": "fullscreen",
          "execute": [
            "printf 'fake window fullscreen app=%s enabled=%s\\n' values(app, enabled)"
          ],
          "help": {
            "text": "Echo",
            "variables": [
              {
                "name": "app",
                "text": "app",
                "default": ""
              },
              {
                "name": "enabled",
                "text": "e",
                "default": "true",
                "arg": true
              }
            ]
          }
        }
      ]
    },
    {
      "name": "computer:fake:clipboard",
      "commands": [
        {
          "name": "read",
          "execute": [
            "echo '{\"text\":\"fake clipboard\"}'"
          ]
        },
        {
          "name": "paste",
          "execute": [
            "printf 'fake clipboard paste text=%s\\n' values(text)"
          ],
          "help": {
            "text": "Echo",
            "variables": [
              {
                "name": "text",
                "text": "t",
                "default": ""
              }
            ]
          }
        }
      ]
    },
    {
      "name": "computer:legacy",
      "commands": [
        {
          "name": "screen",
          "execute": [
            "profile:computer:legacy:screen"
          ],
          "help": {
            "text": "List displays, capture images and recognize text"
          }
        }
      ]
    },
    {
      "name": "computer:future",
      "commands": [
        {
          "name": "provider",
          "execute": [
            "profile:computer:future:provider"
          ],
          "help": {
            "text": "Inspect platform support and run conformance tests"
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
        },
        {
          "name": "notes",
          "execute": [
            "echo '- Fake notes: nothing here is real.'"
          ]
        }
      ]
    },
    {
      "name": "computer:fake:screen",
      "commands": [
        {
          "name": "capture",
          "execute": [
            "printf 'fake screenshot app=%s maxWidth=%s region=%s clipboard=%s\\n' values(app, maxWidth, region, clipboard)"
          ],
          "help": {
            "text": "Echo",
            "variables": [
              {
                "name": "app",
                "text": "app",
                "default": ""
              },
              {
                "name": "maxWidth",
                "text": "max",
                "default": "1568"
              },
              {
                "name": "region",
                "text": "region",
                "default": "full"
              },
              {
                "name": "clipboard",
                "text": "clipboard",
                "default": "false"
              }
            ]
          }
        }
      ]
    },
    {
      "name": "computer:fake:menu",
      "commands": [
        {
          "name": "list",
          "execute": [
            "printf 'fake menu app=%s path=%s\\n' values(app, path)"
          ],
          "help": {
            "text": "Echo",
            "variables": [
              {
                "name": "app",
                "text": "app",
                "default": ""
              },
              {
                "name": "path",
                "text": "path",
                "default": ""
              }
            ]
          }
        },
        {
          "name": "click",
          "execute": [
            "printf 'fake menu app=%s path=%s\\n' values(app, path)"
          ],
          "help": {
            "text": "Echo",
            "variables": [
              {
                "name": "app",
                "text": "app",
                "default": ""
              },
              {
                "name": "path",
                "text": "path",
                "default": ""
              }
            ]
          }
        }
      ]
    },
    {
      "name": "computer:legacy:screen",
      "commands": [
        {
          "name": "list",
          "execute": [
            "echo '{\"displays\":[]}'"
          ]
        }
      ]
    },
    {
      "name": "computer:future:provider",
      "commands": [
        {
          "name": "info",
          "execute": [
            "echo '{\"provider\":\"future\",\"contract\":3}'"
          ]
        },
        {
          "name": "notes",
          "execute": [
            "echo '- future notes'"
          ]
        }
      ]
    }
  ]
}
```

```beforeEach
rm -rf state
```

```afterAll
rm -rf state
```

## dispatching

### should pass the given flags and keep the provider's defaults

```execute
aux4 computer screen capture --provider fake --app Calculator
```

```expect
fake screenshot app=Calculator maxWidth=1568 region=full clipboard=false
```

### should keep working while the stop switch is on (read-only)

```execute
export AUX4_COMPUTER_STATE_DIR=$PWD/state; aux4 computer stop > /dev/null; aux4 computer screen capture --provider fake --app Calculator --maxWidth 800
```

```expect
fake screenshot app=Calculator maxWidth=800 region=full clipboard=false
```

### should forward the region and destination

```execute
aux4 computer screen capture --provider fake --region 10,20,30,40 --clipboard true
```

```expect
fake screenshot app= maxWidth=1568 region=10,20,30,40 clipboard=true
```

### should block clipboard capture while stopped

```execute
AUX4_COMPUTER_STOP=1 aux4 computer screen capture --provider fake --clipboard true 2>&1 | jq .stopped
```

```expect
true
```
