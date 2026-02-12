package rpc

import (
	"context"
	"time"

	pb "odynam/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func JoinNetwork(target string, self *pb.NodeInfo) ([]*pb.NodeInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	conn, err := grpc.DialContext(
		ctx,
		target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(), // wait until connection is established
	)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	client := pb.NewDHTServiceClient(conn)

	resp, err := client.Join(ctx, &pb.JoinRequest{
		Node: self,
	})
	if err != nil {
		return nil, err
	}

	return resp.KnownNodes, nil
}
