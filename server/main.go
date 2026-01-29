package main

import (
	user "grpc-go/proto/gen"
	"log"
	"net"

	server "grpc-go/server/internal"

	"google.golang.org/grpc"
)

func main() {
	lis, err := net.Listen("tcp", ":8300")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	usr := server.Server{}

	grpcServer := grpc.NewServer()

	user.RegisterUserServiceServer(grpcServer, &usr)

	log.Println("Listening on Port: 8300!")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %s", err)
	}
}
