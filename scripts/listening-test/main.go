// Command listening-test asks whether the changes of Result 28 can be heard. It is
// the tool of docs/physical-objective-validation.md, Result 30, and PLAN.md N30.
//
//	go run ./scripts/listening-test -listener <name>
//
// It serves a page on this machine only. Each of the five changes N23 to N27 is one
// comparison: the drum that ships against the same drum with that change taken back,
// at the same pitch and loudness. The listener hears A, B and X, and says sixteen
// times which of the two X is. Twelve right answers count as audible.
//
// Answers go to fits/listening-test/<name>.json after every trial, and running the
// command again takes the test up where it stopped.
package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"sync"
	"time"
)

//go:embed page.html
var page []byte

var listenerName = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func main() {
	listener := flag.String("listener", "first", "name of the listener's result file: letters, digits, - and _")
	directory := flag.String("results", "fits/listening-test", "directory of the result files")
	oldDrum := flag.String("old", "scripts/glide-curve/drum-v0.2.0.json", "the drum of v0.2.0")
	address := flag.String("address", "127.0.0.1:8730", "address the page is served on")
	open := flag.Bool("open", true, "open the page in the browser")

	flag.Parse()

	if err := run(*listener, *directory, *oldDrum, *address, *open); err != nil {
		fmt.Fprintln(os.Stderr, "listening-test:", err)
		os.Exit(1)
	}
}

func run(listener, directory, oldDrum, address string, open bool) error {
	if !listenerName.MatchString(listener) {
		return fmt.Errorf("-listener %q: only letters, digits, - and _", listener)
	}

	fmt.Println("rendering the five pairs ...")

	clips, err := renderAll(oldDrum)
	if err != nil {
		return err
	}

	path := filepath.Join(directory, listener+".json")

	subject, err := openSession(path, coin)
	if err != nil {
		return err
	}

	socket, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}

	url := "http://" + socket.Addr().String()
	fmt.Printf("open %s\nanswers are kept in %s; stop with Ctrl-C whenever you like\n", url, path)

	if open {
		openBrowser(url)
	}

	server := &http.Server{Handler: newHandler(subject, clips), ReadHeaderTimeout: 5 * time.Second}

	return server.Serve(socket)
}

func renderAll(oldPath string) (map[string]clipPair, error) {
	shipped, old, err := loadDrums(oldPath)
	if err != nil {
		return nil, err
	}

	clips := map[string]clipPair{}

	for _, change := range changes {
		before, err := variant(shipped, old, change)
		if err != nil {
			return nil, err
		}

		pair, err := renderPair(shipped, before)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", change.ID, err)
		}

		if clips[change.ID], err = pair.encode(); err != nil {
			return nil, fmt.Errorf("%s: %w", change.ID, err)
		}
	}

	return clips, nil
}

// openBrowser is a convenience. The address is printed, so a failure costs a click.
func openBrowser(url string) {
	command := "xdg-open"
	if runtime.GOOS == "darwin" {
		command = "open"
	}

	_ = exec.Command(command, url).Start()
}

// view is all the page is told. It names neither the change that is playing nor X,
// and it has no score for a comparison that is not finished.
type view struct {
	Trial               int      `json:"trial"`
	Run                 string   `json:"run"`
	Comparison          int      `json:"comparison"`
	Comparisons         int      `json:"comparisons"`
	TrialInComparison   int      `json:"trialInComparison"`
	TrialsPerComparison int      `json:"trialsPerComparison"`
	Results             []result `json:"results"`
	Done                bool     `json:"done"`
}

// handler serves the page, the three clips of the open trial, and takes the answer.
type handler struct {
	// run tells this start of the program from the ones before. X is drawn anew when a
	// session is taken up again, so a page that stayed open has heard another X under
	// the same trial number, and what it says must not be scored.
	run     string
	mutex   sync.Mutex
	session *session
	clips   map[string]clipPair
}

func newHandler(subject *session, clips map[string]clipPair) http.Handler {
	served := &handler{run: strconv.FormatUint(rand.Uint64(), 36), session: subject, clips: clips}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	})
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, _ *http.Request) {
		served.mutex.Lock()
		defer served.mutex.Unlock()

		served.writeState(w)
	})
	mux.HandleFunc("GET /clip/{side}", served.clip)
	mux.HandleFunc("POST /api/answer", served.answer)

	return mux
}

func (h *handler) writeState(writer http.ResponseWriter) {
	answered := len(h.session.Trials)

	writer.Header().Set("Content-Type", "application/json")
	writer.Header().Set("Cache-Control", "no-store")

	_ = json.NewEncoder(writer).Encode(view{
		Trial: answered, Run: h.run,
		Comparison: answered / trialsPerChange, Comparisons: len(changes),
		TrialInComparison: answered % trialsPerChange, TrialsPerComparison: trialsPerChange,
		Results: h.session.results(), Done: h.session.done(),
	})
}

// clip is asked for a trial of a run, so that a page left open cannot play the X of one
// trial and answer another.
func (h *handler) clip(writer http.ResponseWriter, request *http.Request) {
	index, err := strconv.Atoi(request.URL.Query().Get("trial"))
	if err != nil {
		http.Error(writer, "which trial?", http.StatusBadRequest)

		return
	}

	h.mutex.Lock()
	defer h.mutex.Unlock()

	if h.session.done() || index != len(h.session.Trials) || request.URL.Query().Get("run") != h.run {
		http.Error(writer, errOtherTrial.Error(), http.StatusConflict)

		return
	}

	var wantA bool

	switch request.PathValue("side") {
	case "a":
		wantA = true
	case "b":
	case "x":
		wantA = h.session.xIsA
	default:
		http.NotFound(writer, request)

		return
	}

	current := h.session.current()

	sound := h.clips[current].before
	if wantA == h.session.AfterIsA[current] {
		sound = h.clips[current].after
	}

	writer.Header().Set("Content-Type", "audio/wav")
	writer.Header().Set("Cache-Control", "no-store")
	_, _ = writer.Write(sound)
}

func (h *handler) answer(writer http.ResponseWriter, request *http.Request) {
	var given struct {
		Trial  int    `json:"trial"`
		Run    string `json:"run"`
		Answer string `json:"answer"`
	}

	err := json.NewDecoder(http.MaxBytesReader(writer, request.Body, 1024)).Decode(&given)
	if err != nil || (given.Answer != "a" && given.Answer != "b") {
		http.Error(writer, "the answer is a or b", http.StatusBadRequest)

		return
	}

	h.mutex.Lock()
	defer h.mutex.Unlock()

	if given.Run != h.run {
		http.Error(writer, errOtherTrial.Error(), http.StatusConflict)

		return
	}

	switch err := h.session.answer(given.Trial, given.Answer == "a"); {
	case errors.Is(err, errOtherTrial):
		http.Error(writer, err.Error(), http.StatusConflict)
	case err != nil:
		http.Error(writer, "the answer could not be saved: "+err.Error(), http.StatusInternalServerError)
	default:
		h.writeState(writer)
	}
}
