package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
)

const (
	trialsPerChange = 16

	// rightToBeAudible is reached by guessing alone in 3.8 % of all tests of sixteen.
	rightToBeAudible = 12
)

var errOtherTrial = errors.New("this trial is not the open one")

// trial is one answer. What X will be next is never written down.
type trial struct {
	XIsA      bool `json:"xIsA"`
	AnsweredA bool `json:"answeredA"`
}

// record is what the session file holds.
type record struct {
	// Order is the order the changes are asked in, drawn for each listener.
	Order []string `json:"order"`
	// AfterIsA says for each change whether A is the drum that ships.
	AfterIsA map[string]bool `json:"afterIsA"`
	// Trials are the answers so far, sixteen to a change.
	Trials []trial `json:"trials"`
}

// session is one listener's test.
type session struct {
	record

	path string
	draw func() bool
	xIsA bool
}

func coin() bool { return rand.IntN(2) == 0 }

// openSession takes up the session in path, or starts one if there is no such file.
func openSession(path string, draw func() bool) (*session, error) {
	subject := &session{path: path, draw: draw}

	content, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		subject.AfterIsA = map[string]bool{}
		for _, change := range changes {
			subject.Order = append(subject.Order, change.ID)
			subject.AfterIsA[change.ID] = draw()
		}

		rand.Shuffle(len(subject.Order), func(i, j int) {
			subject.Order[i], subject.Order[j] = subject.Order[j], subject.Order[i]
		})

		if err := subject.save(); err != nil {
			return nil, err
		}
	case err != nil:
		return nil, err
	default:
		if err := json.Unmarshal(content, &subject.record); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}

		if err := subject.check(); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
	}

	subject.xIsA = draw()

	return subject, nil
}

// check refuses a file that is not a session of this test.
func (s *session) check() error {
	if len(s.Order) != len(changes) || len(s.Trials) > len(changes)*trialsPerChange {
		return errors.New("not a session of this listening test")
	}

	for _, change := range changes {
		if _, drawn := s.AfterIsA[change.ID]; !drawn || !slices.Contains(s.Order, change.ID) {
			return fmt.Errorf("not a session of this listening test: %s is missing", change.ID)
		}
	}

	return nil
}

// save writes beside the file and renames, so that a crash leaves the old answers.
func (s *session) save() error {
	content, err := json.MarshalIndent(s.record, "", "  ")
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}

	if err := os.WriteFile(s.path+".tmp", append(content, '\n'), 0o644); err != nil {
		return err
	}

	return os.Rename(s.path+".tmp", s.path)
}

func (s *session) done() bool { return len(s.Trials) == len(changes)*trialsPerChange }

// current is the change being asked about. There is none once the test is done.
func (s *session) current() string { return s.Order[len(s.Trials)/trialsPerChange] }

// answer records the answer to the open trial and draws the next X.
func (s *session) answer(index int, saysA bool) error {
	if s.done() || index != len(s.Trials) {
		return errOtherTrial
	}

	s.Trials = append(s.Trials, trial{XIsA: s.xIsA, AnsweredA: saysA})

	if err := s.save(); err != nil {
		s.Trials = s.Trials[:index]

		return err
	}

	s.xIsA = s.draw()

	return nil
}

// result is the outcome of one finished comparison.
type result struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Right   int    `json:"right"`
	Trials  int    `json:"trials"`
	Audible bool   `json:"audible"`
	// Chance is how often guessing does at least this well.
	Chance float64 `json:"chance"`
}

// results are the finished comparisons. An unfinished one is left out, because a
// listener who sees a score decides when to stop.
func (s *session) results() []result {
	finished := make([]result, 0, len(changes))

	for finishedAt := range len(s.Trials) / trialsPerChange {
		right := 0

		for _, trial := range s.Trials[finishedAt*trialsPerChange : (finishedAt+1)*trialsPerChange] {
			if trial.XIsA == trial.AnsweredA {
				right++
			}
		}

		index := slices.IndexFunc(changes, func(change change) bool { return change.ID == s.Order[finishedAt] })
		finished = append(finished, result{
			ID: s.Order[finishedAt], Title: changes[index].Title,
			Right: right, Trials: trialsPerChange, Audible: right >= rightToBeAudible,
			Chance: chanceOfGuessing(right, trialsPerChange),
		})
	}

	return finished
}

// chanceOfGuessing is the probability of at least right correct answers in trials
// tosses of a coin.
func chanceOfGuessing(right, trials int) float64 {
	term, sum := 1.0, 0.0

	for k := range trials + 1 {
		if k >= right {
			sum += term
		}

		term *= float64(trials-k) / float64(k+1)
	}

	for range trials {
		sum /= 2
	}

	return sum
}
