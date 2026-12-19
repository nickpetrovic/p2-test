package tally

import (
	"errors"
	"maps"
	"sort"
	"sync"
)

var ErrUnknownOption = errors.New("tally: unknown option")

type Poll struct {
	mu     sync.Mutex
	counts map[string]int
}

func NewPoll(options ...string) *Poll {
	counts := make(map[string]int, len(options))
	for _, option := range options {
		counts[option] = 0
	}

	return &Poll{counts: counts}
}

func (p *Poll) Vote(option string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if _, known := p.counts[option]; !known {
		return ErrUnknownOption
	}

	p.counts[option]++

	return nil
}

func (p *Poll) Results() map[string]int {
	p.mu.Lock()
	defer p.mu.Unlock()

	return maps.Clone(p.counts)
}

type Standing struct {
	Option string `json:"option"`
	Votes  int    `json:"votes"`
}

func (p *Poll) Top(limit int) []Standing {
	standings := make([]Standing, 0, len(p.counts))
	for option, votes := range p.counts {
		standings = append(standings, Standing{Option: option, Votes: votes})
	}

	sort.Slice(standings, func(i, j int) bool {
		return standings[i].Votes > standings[j].Votes
	})

	return standings[:limit]
}
