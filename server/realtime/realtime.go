package realtime

import (
	"io"
	"log"
	"sync"

	pb "kcs-trial-class/openworld-server/game/realtime"
)

type Client struct {
	id     string
	stream pb.RealtimeService_ConnectServer
}

type Server struct {
	pb.UnimplementedRealtimeServiceServer
	mu      sync.Mutex
	clients map[string]*Client
}

func New() *Server {
	return &Server{
		clients: make(map[string]*Client),
	}
}

func (s *Server) Connect(stream pb.RealtimeService_ConnectServer) error {
	// 最初のメッセージで playerId を受け取る
	first, err := stream.Recv()
	if err != nil {
		return err
	}

	client := &Client{
		id:     first.PlayerId,
		stream: stream,
	}

	s.mu.Lock()
	s.clients[client.id] = client
	s.mu.Unlock()

	log.Println("connected:", client.id)

	// 受信ループ
	for {
		msg, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			break
		}

		s.broadcast(msg)
	}

	s.mu.Lock()
	delete(s.clients, client.id)
	s.mu.Unlock()

	log.Println("disconnected:", client.id)
	return nil
}

func (s *Server) broadcast(state *pb.ClientState) {
	s.mu.Lock()
	defer s.mu.Unlock()

	world := &pb.WorldState{}

	for _, c := range s.clients {
		world.Players = append(world.Players, &pb.PlayerState{
			PlayerId:  state.PlayerId,
			Transform: state.Transform,
		})
		c.stream.Send(world)
	}
}
