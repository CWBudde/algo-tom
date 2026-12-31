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
	run := runOf(t, server.URL)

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
			case "trial", "run", "comparison", "comparisons", "trialInComparison", "trialsPerComparison", "results", "done":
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
			code, header, body := get(t, fmt.Sprintf("%s/clip/%s?trial=%d&run=%s", server.URL, side, trial, run))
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

		code, reply := post(t, server.URL+"/api/answer", answerBody(trial, run, answer))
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

	if code, _, _ := get(t, fmt.Sprintf("%s/clip/x?trial=%d&run=%s", server.URL, total, run)); code != http.StatusConflict {
		t.Errorf("a clip after the end: %d", code)
	}
}

// A page left open while the program is stopped and started again has heard an X that
// was drawn anew since. Its answer must not be scored against the new one.
func TestAPageFromBeforeARestartIsRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.json")
	before := httptest.NewServer(newHandler(newTestSession(t, path, coin), testClips()))
	run := runOf(t, before.URL)

	before.Close()

	subject := newTestSession(t, path, coin)
	after := httptest.NewServer(newHandler(subject, testClips()))

	defer after.Close()

	if code, _, _ := get(t, fmt.Sprintf("%s/clip/x?trial=0&run=%s", after.URL, run)); code != http.StatusConflict {
		t.Errorf("the old page's clip: %d, want %d", code, http.StatusConflict)
	}

	if code, _ := post(t, after.URL+"/api/answer", answerBody(0, run, "a")); code != http.StatusConflict {
		t.Errorf("the old page's answer: %d, want %d", code, http.StatusConflict)
	}

	if len(subject.Trials) != 0 {
		t.Errorf("the old page's answer was recorded: %+v", subject.Trials)
	}

	if code, reply := post(t, after.URL+"/api/answer", answerBody(0, runOf(t, after.URL), "a")); code != http.StatusOK {
		t.Errorf("after a reload: %d %s", code, reply)
	}
}

// runOf is what the page learns when it loads.
func runOf(t *testing.T, url string) string {
	t.Helper()

	var state struct {
		Run string `json:"run"`
	}

	_, _, body := get(t, url+"/api/state")
	if err := json.Unmarshal(body, &state); err != nil || state.Run == "" {
		t.Fatalf("no run in %s (%v)", body, err)
	}

	return state.Run
}

func answerBody(trial int, run, answer string) string {
	return fmt.Sprintf(`{"trial":%d,"run":%q,"answer":%q}`, trial, run, answer)
}

func TestWhatThePageGetsWrongIsRefused(t *testing.T) {
	subject := newTestSession(t, filepath.Join(t.TempDir(), "s.json"), coin)
	server := httptest.NewServer(newHandler(subject, testClips()))

	defer server.Close()

	run := runOf(t, server.URL)

	for path, want := range map[string]int{
		"/clip/x?trial=0&run=" + run: http.StatusOK,
		"/clip/x?trial=1&run=" + run: http.StatusConflict,
		"/clip/x?trial=0":            http.StatusConflict,
		"/clip/x":                    http.StatusBadRequest,
		"/clip/y?trial=0&run=" + run: http.StatusNotFound,
		"/other":                     http.StatusNotFound,
		"/":                          http.StatusOK,
	} {
		if code, _, _ := get(t, server.URL+path); code != want {
			t.Errorf("GET %s: %d, want %d", path, code, want)
		}
	}

	for body, want := range map[string]int{
		answerBody(3, run, "a"):    http.StatusConflict,
		`{"trial":0,"answer":"a"}`: http.StatusConflict,
		answerBody(0, run, "c"):    http.StatusBadRequest,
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
