package main

import (
	"log"
	"net"

	"google.golang.org/grpc"

	lobby "kcs-trial-class/openworld-server/game/lobby"
	realtime "kcs-trial-class/openworld-server/game/realtime"

	lobbySvc "kcs-trial-class/openworld-server/lobby"
	realtimeSvc "kcs-trial-class/openworld-server/realtime"
)

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	lobby.RegisterLobbyServiceServer(grpcServer, lobbySvc.New())
	realtime.RegisterRealtimeServiceServer(grpcServer, realtimeSvc.New())

	log.Println("gRPC server listening :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
