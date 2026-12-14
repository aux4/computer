#### Description

Prints the current provider's description, as defined by the provider contract: `provider` (its name), `contract`
(the contract version it implements), `platform` (`os/arch`), `version` (the provider package version),
`capabilities` (booleans such as `background`, `screen ocr`, `annotate`) and `provider permissions` (the same shape as
`aux4 computer provider permissions`).

The provider only has to be installed: `provider info` is how the contract version is discovered, so it is shown even for a
provider this package would refuse. A provider that predates the contract has no `provider info` command.

#### Usage

```bash
aux4 computer provider info [--provider <name>]
```

--provider  Provider to use: mac, linux or win (default: the one for this operating system; env AUX4_COMPUTER_PROVIDER)

#### Example

```bash
aux4 computer provider info
```

```json
{"capabilities":{"annotate":true,"background":true,"ocr":true},"contract":2,"permissions":{"accessibility":{"granted":true,"guidance":"Accessibility access is granted."}},"platform":"darwin/arm64","provider":"mac","version":"2.0.0"}
```
