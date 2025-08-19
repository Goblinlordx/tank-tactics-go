package game

type Votes map[string]string

type VoteTally map[string]int

func NewVotes() Votes {
	return make(Votes)
}

func (v Votes) Copy() Votes {
	copy := make(Votes)
	for k, v := range v {
		copy[k] = v
	}
	return copy
}

func (v Votes) Tally() VoteTally {
	tally := make(VoteTally)
	for _, vote := range v {
		tally[vote]++
	}
	return tally
}
