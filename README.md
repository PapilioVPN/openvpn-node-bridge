<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img src="assets/banner-light.png" width="100%" alt="PapilioVPN OpenVPN Node Bridge">
  </picture>
  <h1>OpenVPN Node Bridge</h1>
  <p lang="en">A Go library for connecting to OpenVPN Node.</p>
  <p align="center">
    <strong lang="en"><img src="assets/flags/gb.svg" width="24" alt=""> English</strong> ·
    <a href="README.fa.md" lang="fa"><img src="assets/flags/ir-lion-and-sun.svg" width="24" alt=""> فارسی</a> ·
    <a href="README.ru.md" lang="ru"><img src="assets/flags/ru.svg" width="24" alt=""> Русский</a> ·
    <a href="README.zh-CN.md" lang="zh-CN"><img src="assets/flags/cn.svg" width="24" alt=""> 简体中文</a>
  </p>
</div>

## Installation

Add the library to a Go 1.26.12 or newer module.

```sh
go get github.com/PapilioVPN/openvpn-node-bridge/bridge@v1.0.0
```

## Usage Example

Run the example against an isolated OpenVPN Node. It reads the execution status.

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/PapilioVPN/openvpn-node-bridge/bridge"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := bridge.New(os.Getenv("OPENVPN_NODE_SOCKET"))
	if err != nil {
		log.Fatal(err)
	}
	defer client.CloseIdleConnections()

	info, err := client.Info(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Node version: %s\nOpenVPN started: %t\n", info.NodeVersion, info.Started)
}
```

```sh
OPENVPN_NODE_SOCKET=/absolute/path/to/node.sock go run .
```

## Documentation

[Packages and connection](docs/packages.md)

## Contributors

Read the [contributing guide](CONTRIBUTING.md) to work on this repository.

## License

[GNU General Public License version 3](LICENSE)
