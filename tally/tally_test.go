package tally_test

import (
	"errors"
	"sync"
	"testing"

	"github.com/nickpetrovic/p2-test/tally"
)

func TestPoll_VoteCountsEachOption(t *testing.T) {
	t.Parallel()

	poll := tally.NewPoll("tea", "coffee")

	for _, option := range []string{"tea", "coffee", "tea"} {
		if err := poll.Vote(option); err != nil {
			t.Fatalf("Vote(%q) = %v, want nil", option, err)
		}
	}

	results := poll.Results()
	if results["tea"] != 2 || results["coffee"] != 1 {
		t.Fatalf("Results() = %v, want tea 2 and coffee 1", results)
	}
}

func TestPoll_VoteRefusesAnUnknownOption(t *testing.T) {
	t.Parallel()

	poll := tally.NewPoll("tea")

	if err := poll.Vote("water"); !errors.Is(err, tally.ErrUnknownOption) {
		t.Fatalf("Vote(water) = %v, want ErrUnknownOption", err)
	}
}

func TestPoll_VoteIsSafeForConcurrentUse(t *testing.T) {
	t.Parallel()

	poll := tally.NewPoll("tea")

	var voters sync.WaitGroup
	for range 100 {
		voters.Go(func() {
			if err := poll.Vote("tea"); err != nil {
				t.Errorf("Vote(tea) = %v, want nil", err)
			}
		})
	}

	voters.Wait()

	if got := poll.Results()["tea"]; got != 100 {
		t.Fatalf("Results()[tea] = %d, want 100", got)
	}
}

func TestPoll_TopOrdersByVotes(t *testing.T) {
	t.Parallel()

	poll := tally.NewPoll("tea", "coffee", "water")

	for _, option := range []string{"coffee", "tea", "coffee", "coffee", "tea"} {
		if err := poll.Vote(option); err != nil {
			t.Fatalf("Vote(%q) = %v, want nil", option, err)
		}
	}

	top := poll.Top(2)
	if len(top) != 2 || top[0].Option != "coffee" || top[1].Option != "tea" {
		t.Fatalf("Top(2) = %v, want coffee then tea", top)
	}
}
