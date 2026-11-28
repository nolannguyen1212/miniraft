package raft

import "slices"

type NodeID string

const NilNodeID NodeID = ""

type Node struct {
	id    NodeID
	peers []NodeID

	term          int
	state         NodeState
	votedFor      NodeID
	votesReceived map[NodeID]bool

	log *RaftLog
}

func NewNode(id NodeID, peers []NodeID) *Node {
	return &Node{
		id:    id,
		peers: slices.Clone(peers),
		state: Follower,
		log:   NewRaftLog(),
	}
}

type Status struct {
	ID    NodeID
	Term  int
	State NodeState
}

func (n *Node) Status() Status {
	return Status{
		ID:    n.id,
		Term:  n.term,
		State: n.state,
	}
}
