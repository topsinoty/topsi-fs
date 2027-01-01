//go:generate go tool bind
package main

import (
	_ "embed"

	"github.com/topsinoty/topsi-fs/src/adapters"
	"github.com/topsinoty/topsi-fs/src/core"
)

//go:embed rules.toml
var rules []byte

func init() {
	authority := adapters.NewAuthority(rules)

	adapters.Export(core.New(adapters.Storage{}, authority))
}

func main() {}
