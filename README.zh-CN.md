<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img src="assets/banner-light.png" width="100%" alt="PapilioVPN OpenVPN Node Bridge">
  </picture>
  <h1>OpenVPN Node Bridge</h1>
  <p lang="zh-CN">用于连接 OpenVPN Node 的 Go 库。</p>
  <p align="center">
    <a href="README.md" lang="en"><img src="assets/flags/gb.svg" width="24" alt=""> English</a> ·
    <a href="README.fa.md" lang="fa"><img src="assets/flags/ir-lion-and-sun.svg" width="24" alt=""> فارسی</a> ·
    <a href="README.ru.md" lang="ru"><img src="assets/flags/ru.svg" width="24" alt=""> Русский</a> ·
    <strong lang="zh-CN"><img src="assets/flags/cn.svg" width="24" alt=""> 简体中文</strong>
  </p>
</div>

## 安装

在 Go 1.26.12 或更高版本的模块中添加此库。

```sh
go get github.com/PapilioVPN/openvpn-node-bridge/bridge@v1.0.0
```

## 使用示例

在测试 Node 上运行此示例以读取运行状态。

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

## 文档

[Packages and connection](docs/packages.md)

## 参与贡献

参见[贡献指南](CONTRIBUTING.md)。

## 许可证

[GNU General Public License version 3](LICENSE)
