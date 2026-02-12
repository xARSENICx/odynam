package main

import (
	"flag"
	"fmt"
	"log"
	"net"

	"odynam/internal/node"
	"odynam/internal/routing"
	"odynam/internal/rpc"
	pb "odynam/proto"

	"google.golang.org/grpc"
)

func main() {
	port := flag.String("port", "8001", "port to run node")
	bootstrap := flag.String("bootstrap", "", "bootstrap node address")
	flag.Parse()

	address := "localhost:" + *port
	n := node.NewNode(address)

	fmt.Println("Node started")
	fmt.Println("Address:", address)
	fmt.Println("ID:", n.IDStr)

	// Start TCP listener
	lis, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatal(err)
	}

	// Start gRPC server
	grpcServer := grpc.NewServer()
	pb.RegisterDHTServiceServer(grpcServer, rpc.NewServer(n))

	go func() {
		log.Println("Listening on", address)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatal(err)
		}
	}()

	// Bootstrap join (AFTER server is up)
	if *bootstrap != "" {
		fmt.Println("Joining network via", *bootstrap)

		self := &pb.NodeInfo{
			Id:      n.IDStr,
			Address: n.Address,
		}

		knownNodes, err := rpc.JoinNetwork(*bootstrap, self)
		if err != nil {
			log.Println("Join failed:", err)
		} else {
			fmt.Println("Joined successfully!")

			for _, peer := range knownNodes {
				n.Peers[peer.Address] = peer.Id
			}

			fmt.Println("Discovered peers:", len(n.Peers))

			// NOW test routing
			target := node.HashString("test-key")
			closest := routing.FindClosestPeers(n, target, 2)
			fmt.Println("Closest peers:", closest)

			key := "apple"
			value := []byte("red")

			targetID := node.HashString(key)
			closestForStore := routing.FindClosestPeers(n, targetID, 1)

			if len(closestForStore) == 0 {
				// no peers yet, store locally
				n.Store.Put(key, value)
				fmt.Println("Stored locally:", key)
			} else {
				target := closestForStore[0]

				if target == n.Address {
					n.Store.Put(key, value)
					fmt.Println("Stored locally:", key)
				} else {
					rpc.StoreOnNode(target, key, value)
					fmt.Println("Sent store to:", target)
				}
			}
		}
		if val, ok := n.Store.Get("apple"); ok {
			fmt.Println(">>> I HAVE apple =", string(val), "on", n.Address)
		}
	}

	// Keep the node running forever
	select {}
}
