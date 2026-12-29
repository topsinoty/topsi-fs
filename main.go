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
