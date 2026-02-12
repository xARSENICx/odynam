package node

import (
	"odynam/internal/storage"
)

type Node struct {
	ID      [32]byte
	IDStr   string
	Address string

	Store *storage.Storage

	Peers map[string]string // address -> id
}

func NewNode(address string) *Node {
	id := HashString(address)

	return &Node{
		ID:      id,
		IDStr:   HashToString(id),
		Address: address,
		Store:   storage.NewStorage(),
		Peers:   make(map[string]string),
	}
}
