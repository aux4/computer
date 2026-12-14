#### Description

List the menu bar and its items. List the menu bar without activating a menu item. Use `menu click` to choose an item.

#### Usage

```bash
aux4 computer menu list [--app <value>] [--depth <value>] [--provider <value>]
```

- `--app`  App whose menu bar to use: name or platform id (default: the frontmost app).
- `--depth`  Menu levels to list: 1 = menu titles, 2 = their items (default), 3+ = submenus (provider default: 2).
- `--provider`  Provider to use: mac, linux or win (default: the one for this operating system; env AUX4_COMPUTER_PROVIDER).

#### Example

```bash
aux4 computer menu list --app Editor --depth 2
```
