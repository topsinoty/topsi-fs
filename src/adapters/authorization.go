package adapters

import (
	"go.bytecodealliance.org/cm"

	"github.com/topsinoty/topsi-fs/modules/bindings/policy"
	"github.com/topsinoty/topsi-fs/modules/bindings/process"
	"github.com/topsinoty/topsi-fs/src/core"
	"github.com/topsinoty/topsi-lib/go/input"
	"github.com/topsinoty/topsi-lib/go/types"
	"github.com/topsinoty/topsi-lib/go/values"
	"github.com/topsinoty/topsi-lib/go/wire"
)

type Authority struct {
	rules types.Rules
}

func NewAuthority(source []byte) Authority {
	declared, _ := input.TOML[struct{ Allow []types.Rule }](source, values.Invalid)

	return Authority{rules: types.Rules(cm.ToList(declared.Allow))}
}

func (authority Authority) Caller() (core.Caller, error) {
	origin, err := wire.Take(process.Origin())

	return core.Caller{
		Process: string(origin.Process),
		Authorize: func(path, operation string) error {
			return wire.Ended(policy.Check(types.ID(operation), origin.Roles, authority.rules, types.ID(path)))
		},
	}, err
}
