# keenetic
Go client library for Keenetic Router RCI API

![Terminal](https://raw.githubusercontent.com/korsajan/keenetic/main/assets/banner.svg)


[![Go Reference](https://pkg.go.dev/badge/github.com/korsajan/keenetic.svg)](https://pkg.go.dev/github.com/korsajan/keenetic)
## Info

```
Model:     Keenetic RACER (KN-1810)
Firmware:  4.3.6.3
Status:    Active development
```

## Installation

```bash
go get github.com/korsajan/keenetic
```

## Usage

```go
package main

import (
	"context"
	"log"

	"github.com/korsajan/keenetic"
)

func main() {
	client := keenetic.NewClient("http://192.168.1.1", keenetic.Auth{
		Login:    "admin",
		Password: "password",
	})

	ctx := context.Background()
	client.Authenticate(ctx)

	// devices
	devices, _ := client.GetDevicesInfo(ctx)
	for device := range devices {
		if device.IsOnline() {
			log.Printf("%s: %s", device.Name, device.IP)
		}
	}

	// manage devices
	client.BlockDevice(ctx, "aa:bb:cc:dd:ee:ff")
	client.SetDevicePriority(ctx, "aa:bb:cc:dd:ee:ff", 7)

	// manage routes
	route := keenetic.Route{
		Host:      "8.8.8.8",
		Interface: "OpenVPN0",
		Auto:      true,
	}
	client.AddRoute(ctx, route, true)
}
```

## Testing

```bash
cd examples/
go test -v
```

## Documentation

[pkg.go.dev/github.com/korsajan/keenetic](https://pkg.go.dev/github.com/korsajan/keenetic)

## License

MIT