package raft

import "errors"

var ErrUnreachable = errors.New("peer is unreachable")

type Transport interface {
	RequestVote(to NodeID, req VoteRequest) (VoteResponse, error)
}
