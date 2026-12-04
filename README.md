# avassa-go-sdk

Go client for the [Avassa](https://www.avassa.io/) configuration API. It is used by
[terraform-provider-avassa](https://github.com/avassa-systems/terraform-provider-avassa).

## Layout

| Path | Contents |
|---|---|
| `client.go`, `credentials.go` | HTTP client and credential resolution (handwritten) |
| `model/` | Go types for the API objects (generated, do not edit) |
| `services/` | One service per API object with Create/Get/Replace/Delete (generated, do not edit) |

## Usage

```go
import (
	avassasdk "github.com/avassa-systems/avassa-go-sdk"
	"github.com/avassa-systems/avassa-go-sdk/services"
)

client, err := avassasdk.NewClient(avassasdk.Config{Profile: "my-profile"})
if err != nil {
	return err
}

res, err := services.NewSiteService(client).Get(ctx, "my-site")
if err != nil {
	return err
}
if res.NotFound {
	// ...
}
fmt.Println(res.Site.Name)
```

Credentials are resolved in this order:

1. `Config.Profile`: a `supctl` profile, read from `Config.ProfilePath`, `AVASSA_PROFILE_DIR`,
   `SUPCTL_PROFILE_DIR` or `$XDG_CONFIG_HOME/supctl/profiles`.
2. `Config.BaseURL` and `Config.Token`.
3. The `AVASSA_PROFILE` environment variable.
4. The `AVASSA_API_URL` and `AVASSA_AUTH_TOKEN` environment variables.

## Development

`model/` and `services/` are generated from the Avassa API definitions. To regenerate them
from a checkout of the generator repository in `../code` (override with `CODE_DIR=...`):

```shell
make sync-generated   # regenerates and runs make fmt
make build vet
```

Run `make fmt` before committing; the generator output is not gofmt-formatted.
