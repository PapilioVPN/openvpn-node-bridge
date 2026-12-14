<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img src="assets/banner-light.png" width="100%" alt="PapilioVPN OpenVPN Node Bridge">
  </picture>
  <h1>OpenVPN Node Bridge</h1>
  <p lang="ru">Библиотека Go для подключения к OpenVPN Node.</p>
  <p align="center">
    <a href="README.md" lang="en"><img src="assets/flags/gb.svg" width="24" alt=""> English</a> ·
    <a href="README.fa.md" lang="fa"><img src="assets/flags/ir-lion-and-sun.svg" width="24" alt=""> فارسی</a> ·
    <strong lang="ru"><img src="assets/flags/ru.svg" width="24" alt=""> Русский</strong> ·
    <a href="README.zh-CN.md" lang="zh-CN"><img src="assets/flags/cn.svg" width="24" alt=""> 简体中文</a>
  </p>
</div>

## Установка

Добавьте библиотеку в модуль Go версии 1.26.12 или новее.

```sh
go get github.com/PapilioVPN/openvpn-node-bridge/bridge@v1.0.0
```

## Пример использования

Запустите пример на тестовом Node, чтобы прочитать состояние процесса.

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

## Документация

[Packages and connection](docs/packages.md)

## Участие в разработке

Перед началом работы прочтите [руководство для участников](CONTRIBUTING.md).

## Лицензия

[GNU General Public License version 3](LICENSE)
