package rpc

import (
	"context"
	"fmt"
	"odynam/internal/node"
	pb "odynam/proto"
)

type Server struct {
	pb.UnimplementedDHTServiceServer
	Node *node.Node
}

func NewServer(n *node.Node) *Server {
	return &Server{Node: n}
}

func (s *Server) Ping(ctx context.Context, req *pb.PingRequest) (*pb.PingResponse, error) {
	return &pb.PingResponse{Alive: true}, nil
}

func (s *Server) Join(ctx context.Context, req *pb.JoinRequest) (*pb.JoinResponse, error) {
	addr := req.Node.Address
	id := req.Node.Id

	// register new peer
	s.Node.Peers[addr] = id

	println("New peer joined:", addr)

	var peers []*pb.NodeInfo

	// include all known peers
	for a, i := range s.Node.Peers {
		peers = append(peers, &pb.NodeInfo{
			Id:      i,
			Address: a,
		})
	}

	// include self
	peers = append(peers, &pb.NodeInfo{
		Id:      s.Node.IDStr,
		Address: s.Node.Address,
	})

	return &pb.JoinResponse{
		KnownNodes: peers,
	}, nil
}

func (s *Server) Store(ctx context.Context, req *pb.StoreRequest) (*pb.StoreResponse, error) {
	s.Node.Store.Put(req.Key, req.Value)

	fmt.Println(">>> STORED:", req.Key, "on", s.Node.Address)

	return &pb.StoreResponse{Success: true}, nil
}
