package adapters

import (
	"go.bytecodealliance.org/cm"

	"github.com/topsinoty/topsi-fs/modules/bindings/storage"
	"github.com/topsinoty/topsi-fs/src/core"
	"github.com/topsinoty/topsi-lib/go/types"
	"github.com/topsinoty/topsi-lib/go/values"
	"github.com/topsinoty/topsi-lib/go/wire"
)

const (
	treeKey        types.ID = "files/tree"
	revisionPrefix types.ID = "files/revisions/"
)

type Storage struct{}

func (Storage) Load() (core.Tree, bool, error) {
	encoded, found, err := stored(treeKey)

	if err != nil || !found {
		return nil, false, err
	}

	tree, err := decode(encoded)

	return tree, true, err
}

func (Storage) Save(tree core.Tree) error {
	return wire.Ended(storage.Put(cm.ToList(encode(tree)), treeKey))
}

func (Storage) Retain(tree core.Tree) (string, error) {
	encoded := encode(tree)
	revision := values.Pin(encoded)

	return revision, wire.Ended(storage.Put(cm.ToList(encoded), revisionPrefix+types.ID(revision)))
}

func (Storage) Retrieve(revision string) (core.Tree, error) {
	encoded, found, err := stored(revisionPrefix + types.ID(revision))

	if err != nil {
		return nil, err
	}

	if !found {
		return nil, values.Missing
	}

	if values.Pin(encoded) != revision {
		return nil, values.Invalid
	}

	return decode(encoded)
}

func stored(key types.ID) (encoded []byte, found bool, err error) {
	data, err := wire.Take(storage.Get(key))

	if err != nil {
		return nil, false, err
	}

	if bytes := data.Some(); bytes != nil {
		return bytes.Slice(), true, nil
	}

	return nil, false, nil
}
