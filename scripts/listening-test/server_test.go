package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// testClips gives every change two sounds that can be told apart by their bytes.
func testClips() map[string]clipPair {
	clips := map[string]clipPair{}
	for _, change := range changes {
		clips[change.ID] = clipPair{after: []byte("after " + change.ID), before: []byte("before" + change.ID)}
	}

	return clips
}

func get(t *testing.T, url string) (int, http.Header, []byte) {
	t.Helper()

	response, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = response.Body.Close() }()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}

	return response.StatusCode, response.Header, body
}

func post(t *testing.T, url, body string) (int, []byte) {
	t.Helper()

	response, err := http.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = response.Body.Close() }()

	answer, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}

	return response.StatusCode, answer
}

// The whole test over HTTP, by a listener who hears everything. At no point may the
// page be told what X is, which change is playing or how it is going.
func TestTheWholeTestGivesNothingAway(t *testing.T) {
	// Not coins: both sides have to occur, in what A is and in what X is.
	subject := newTestSession(t, filepath.Join(t.TempDir(), "s.json"), script(true, false, false))
	server := httptest.NewServer(newHandler(subject, testClips()))

	defer server.Close()

	total := len(changes) * trialsPerChange

	for trial := range total {
		_, _, state := get(t, server.URL+"/api/state")

		var view map[string]any
		if err := json.Unmarshal(state, &view); err != nil {
			t.Fatal(err)
		}

		finished := trial / trialsPerChange
		if got := len(view["results"].([]any)); got != finished {
			t.Fatalf("trial %d: %d results are shown, want those of the %d finished comparisons", trial, got, finished)
		}

		for key := range view {
			switch key {
			case "trial", "comparison", "comparisons", "trialInComparison", "trialsPerComparison", "results", "done":
			default:
				t.Fatalf("the page is told %q", key)
			}
		}

		if current := subject.Order[finished]; bytes.Contains(state, []byte(current)) {
			t.Fatalf("trial %d: the page is told that it hears %s: %s", trial, current, state)
		}

		// Anything the page is told has to be the same whichever side X is.
		if done, _ := view["done"].(bool); done || view["trial"] != float64(trial) {
			t.Fatalf("trial %d: the page is told %s", trial, state)
		}

		sounds := map[string][]byte{}

		for _, side := range []string{"a", "b", "x"} {
			code, header, body := get(t, fmt.Sprintf("%s/clip/%s?trial=%d", server.URL, side, trial))
			if code != http.StatusOK || header.Get("Cache-Control") != "no-store" {
				t.Fatalf("clip %s: %d, %v", side, code, header)
			}

			sounds[side] = body
		}

		if bytes.Equal(sounds["a"], sounds["b"]) {
			t.Fatal("A and B are one sound")
		}

		if isAfter := bytes.HasPrefix(sounds["a"], []byte("after")); isAfter != subject.AfterIsA[subject.Order[finished]] {
			t.Fatalf("A is the shipped drum: %v, and the session says otherwise", isAfter)
		}

		answer := "b"
		if bytes.Equal(sounds["x"], sounds["a"]) {
			answer = "a"
		} else if !bytes.Equal(sounds["x"], sounds["b"]) {
			t.Fatal("X is neither A nor B")
		}

		code, reply := post(t, server.URL+"/api/answer", fmt.Sprintf(`{"trial":%d,"answer":%q}`, trial, answer))
		if code != http.StatusOK {
			t.Fatalf("answer %d: %d %s", trial, code, reply)
		}

		if (trial+1)%trialsPerChange != 0 && bytes.Contains(reply, []byte(`right":`)) &&
			finished == 0 {
			t.Fatalf("the reply to trial %d has a score in it: %s", trial, reply)
		}
	}

	for _, result := range subject.results() {
		if result.Right != trialsPerChange || !result.Audible {
			t.Errorf("a listener who hears everything got %+v", result)
		}
	}

	if _, _, state := get(t, server.URL+"/api/state"); !bytes.Contains(state, []byte(`"done":true`)) {
		t.Errorf("after the last trial: %s", state)
	}

	if code, _, _ := get(t, fmt.Sprintf("%s/clip/x?trial=%d", server.URL, total)); code != http.StatusConflict {
		t.Errorf("a clip after the end: %d", code)
	}
}

func TestWhatThePageGetsWrongIsRefused(t *testing.T) {
	subject := newTestSession(t, filepath.Join(t.TempDir(), "s.json"), coin)
	server := httptest.NewServer(newHandler(subject, testClips()))

	defer server.Close()

	for path, want := range map[string]int{
		"/clip/x?trial=1": http.StatusConflict,
		"/clip/x":         http.StatusBadRequest,
		"/clip/y?trial=0": http.StatusNotFound,
		"/other":          http.StatusNotFound,
		"/":               http.StatusOK,
	} {
		if code, _, _ := get(t, server.URL+path); code != want {
			t.Errorf("GET %s: %d, want %d", path, code, want)
		}
	}

	for body, want := range map[string]int{
		`{"trial":3,"answer":"a"}`: http.StatusConflict,
		`{"trial":0,"answer":"c"}`: http.StatusBadRequest,
		`nonsense`:                 http.StatusBadRequest,
	} {
		if code, _ := post(t, server.URL+"/api/answer", body); code != want {
			t.Errorf("POST %s: %d, want %d", body, code, want)
		}
	}

	if len(subject.Trials) != 0 {
		t.Errorf("a refused answer was recorded: %+v", subject.Trials)
	}
}
