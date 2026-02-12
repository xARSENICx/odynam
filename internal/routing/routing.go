package routing

import (
	"bytes"
	"encoding/hex"
	"odynam/internal/node"
	"sort"
)

type PeerDistance struct {
	Address  string
	ID       [32]byte
	Distance [32]byte
}

// convert hex string ID -> [32]byte
func HexToID(s string) ([32]byte, error) {
	var id [32]byte
	bytes, err := hex.DecodeString(s)
	if err != nil {
		return id, err
	}
	copy(id[:], bytes)
	return id, nil
}

func FindClosestPeers(n *node.Node, target [32]byte, k int) []string {
	var distances []PeerDistance

	for addr, idStr := range n.Peers {
		peerID, err := HexToID(idStr)
		if err != nil {
			continue
		}

		dist := node.Distance(peerID, target)

		distances = append(distances, PeerDistance{
			Address:  addr,
			ID:       peerID,
			Distance: dist,
		})
	}

	sort.Slice(distances, func(i, j int) bool {
		return bytes.Compare(distances[i].Distance[:], distances[j].Distance[:]) < 0
	})

	var result []string
	for i := 0; i < len(distances) && i < k; i++ {
		result = append(result, distances[i].Address)
	}

	return result
}
