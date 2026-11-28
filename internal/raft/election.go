package raft

import "slices"

type VoteRequest struct {
	Term         int
	CandidateID  NodeID
	LastLogIndex int
	LastLogTerm  int
}

type VoteResponse struct {
	Term        int
	VoterID     NodeID
	VoteGranted bool
}

func (n *Node) StartElection() VoteRequest {
	n.becomeCandidate()
	n.becomeLeaderIfQuorum()

	last := n.log.Last()

	return VoteRequest{
		Term:         n.term,
		CandidateID:  n.id,
		LastLogIndex: last.index,
		LastLogTerm:  last.term,
	}
}

func (n *Node) HandleVoteRequest(req VoteRequest) VoteResponse {
	n.observeTerm(req.Term)

	granted := n.canGrantVote(req)

	if granted {
		n.votedFor = req.CandidateID
	}

	return VoteResponse{
		Term:        n.term,
		VoterID:     n.id,
		VoteGranted: granted,
	}
}

func (n *Node) HandleVoteResponse(resp VoteResponse) {
	n.observeTerm(resp.Term)

	if n.state != Candidate {
		return
	}

	if resp.Term != n.term {
		return
	}

	if !resp.VoteGranted {
		return
	}

	if !slices.Contains(n.peers, resp.VoterID) {
		return
	}

	n.votesReceived[resp.VoterID] = true
	n.becomeLeaderIfQuorum()
}

func (n *Node) canGrantVote(req VoteRequest) bool {
	if n.term != req.Term {
		return false
	}

	if n.votedFor != NilNodeID && n.votedFor != req.CandidateID {
		return false
	}

	return n.log.IsUpToDate(req.LastLogTerm, req.LastLogIndex)
}

func (n *Node) becomeLeaderIfQuorum() {
	if len(n.votesReceived) >= n.quorum() {
		n.becomeLeader()
	}
}

func (n *Node) quorum() int {
	clusterSize := len(n.peers) + 1
	return clusterSize/2 + 1
}
