//go:generate go run github.com/topsinoty/topsi-lib/go/cmd/bind
package main

import (
	_ "embed"

	"github.com/topsinoty/topsi-fs/adapters"
	"github.com/topsinoty/topsi-fs/core"
)

//go:embed rules.toml
var rules []byte

func init() {
	authority := adapters.NewAuthority(rules)

	adapters.Export(core.New(adapters.Storage{}, authority))
}

func main() {}
