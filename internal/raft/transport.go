package raft

import (
	"context"
	"errors"
)

var ErrUnreachable = errors.New("peer is unreachable")

type Transport interface {
	RequestVote(
		ctx context.Context,
		nodeID NodeID,
		req VoteRequest,
	) (VoteResponse, error)
}
