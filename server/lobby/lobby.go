package lobby

import (
	"context"
	"sync"

	common "openworld/game-server/common"
	pb "openworld/game-server/game/lobby"
)

type Server struct {
	pb.UnimplementedLobbyServiceServer
	mu      sync.Mutex
	players map[string]bool
}

func New() *Server {
	return &Server{
		players: make(map[string]bool),
	}
}

func (s *Server) Join(ctx context.Context, req *pb.JoinRequest) (*pb.JoinReply, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.players[req.PlayerId] = true
	return &pb.JoinReply{Success: true}, nil
}

func (s *Server) Leave(ctx context.Context, req *pb.LeaveRequest) (*common.Empty, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.players, req.PlayerId)
	return &common.Empty{}, nil
}
