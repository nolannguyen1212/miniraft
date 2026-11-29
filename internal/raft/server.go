package raft

import (
	"context"
	"math/rand/v2"
	"slices"
	"sync"
	"time"

	raftv1 "github.com/nolannguyen1212/miniraft/proto/raft/v1"
)

type Config struct {
	ElectionTimeout time.Duration
}

type Server struct {
	mu        sync.Mutex
	node      *Node
	transport Transport
	cfg       Config
}

func NewServer(node *Node, transport Transport, cfg Config) *Server {
	return &Server{
		node:      node,
		transport: transport,
		cfg:       cfg,
	}
}

func (s *Server) Start(ctx context.Context) {
	go s.run(ctx)
}

func (s *Server) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.node.Status()
}

func (s *Server) HandleVoteRequest(req *raftv1.RequestVoteRequest) *raftv1.RequestVoteResponse {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.node.HandleVoteRequest(req)
}

func (s *Server) run(ctx context.Context) {
	for {
		select {
		case <-time.After(s.randomTimeout()):
			s.startElection(ctx)
		case <-ctx.Done():
			return
		}
	}
}

func (s *Server) randomTimeout() time.Duration {
	return s.cfg.ElectionTimeout + rand.N(s.cfg.ElectionTimeout)
}

func (s *Server) startElection(ctx context.Context) {
	s.mu.Lock()

	if s.node.state == Leader {
		s.mu.Unlock()
		return
	}

	req := s.node.StartElection()
	peers := slices.Clone(s.node.peers)

	s.mu.Unlock()

	for _, nodeID := range peers {
		resp, err := s.transport.RequestVote(ctx, nodeID, req)
		if err != nil {
			continue
		}

		s.mu.Lock()
		s.node.HandleVoteResponse(resp)
		s.mu.Unlock()
	}
}
