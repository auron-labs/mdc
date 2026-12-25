package cli

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/docker/compose/v5/pkg/api"
	"github.com/docker/go-units"
	"github.com/moby/buildkit/client"
	"github.com/opencontainers/go-digest"
)

// maxBuildLogBytes bounds how much of a step's output is kept for errors.
const maxBuildLogBytes = 8 << 10

// maxBuildLogLines is how much of a failed step's output the error includes.
const maxBuildLogLines = 15

// buildLog turns BuildKit's raw progress stream into one event per build step.
// BuildKit's own rendering would tear the live view.
type buildLog struct {
	events api.EventProcessor

	mu    sync.Mutex
	steps map[digest.Digest]*buildStep
	// order lists the steps as BuildKit first reported them.
	order []digest.Digest
}

type buildStep struct {
	vertex client.Vertex
	output []byte
	// status is the latest transfer or export reported without output.
	status    string
	transfers map[string]client.VertexStatus
}

func newBuildLog(events api.EventProcessor) *buildLog {
	return &buildLog{events: events, steps: map[digest.Digest]*buildStep{}}
}

// Write takes one JSON encoded client.SolveStatus per call, as BuildKit's
// rawjson display writes them.
func (l *buildLog) Write(p []byte) (int, error) {
	var status client.SolveStatus
	if err := json.Unmarshal(p, &status); err != nil {
		return 0, fmt.Errorf("read build progress: %w", err)
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	var changed []digest.Digest
	for _, v := range status.Vertexes {
		l.step(v.Digest).vertex = *v
		changed = append(changed, v.Digest)
	}
	for _, s := range status.Statuses {
		step := l.step(s.Vertex)
		step.status = s.ID
		step.transfers[s.ID] = *s
		changed = append(changed, s.Vertex)
	}
	for _, entry := range status.Logs {
		step := l.step(entry.Vertex)
		step.output = append(step.output, entry.Data...)
		if extra := len(step.output) - maxBuildLogBytes; extra > 0 {
			step.output = step.output[extra:]
		}
		changed = append(changed, entry.Vertex)
	}

	var events []api.Resource
	sent := map[digest.Digest]bool{}
	for _, id := range changed {
		if event, ok := l.steps[id].event(); ok && !sent[id] {
			events = append(events, event)
			sent[id] = true
		}
	}
	if len(events) > 0 {
		l.events.On(events...)
	}
	return len(p), nil
}

func (l *buildLog) step(id digest.Digest) *buildStep {
	s, ok := l.steps[id]
	if !ok {
		s = &buildStep{transfers: map[string]client.VertexStatus{}}
		l.steps[id] = s
		l.order = append(l.order, id)
	}
	return s
}

// event describes the step, once it has started.
func (s *buildStep) event() (api.Resource, bool) {
	v := s.vertex
	if v.Name == "" || (v.Started == nil && v.Completed == nil && v.Error == "") {
		return api.Resource{}, false
	}
	name, _, _ := strings.Cut(v.Name, "\n")
	event := api.Resource{ID: name, Status: api.Working}
	switch {
	case v.Error != "":
		event.Status, event.Text = api.Error, v.Error
	case v.Completed != nil:
		event.Status = api.Done
		if v.Cached {
			event.Text = "CACHED"
		} else if v.Started != nil {
			event.Text = v.Completed.Sub(*v.Started).Round(100 * time.Millisecond).String()
		}
	default:
		event.Details = s.activity()
	}
	return event, true
}

// activity is what a running step is doing: its latest line of output, or else
// how far its transfers are.
func (s *buildStep) activity() string {
	lines := outputLines(s.output)
	if len(lines) > 0 {
		return lines[len(lines)-1]
	}
	var current, total int64
	for _, t := range s.transfers {
		if t.Total > 0 {
			current += t.Current
			total += t.Total
		}
	}
	if total > 0 {
		return units.HumanSize(float64(current)) + " / " + units.HumanSize(float64(total))
	}
	if t := s.transfers[s.status]; t.Current > 0 {
		return s.status + " " + units.HumanSize(float64(t.Current))
	}
	return s.status
}

// outputLines splits a step's output into printable lines. Carriage returns
// end a line too, so redrawn progress shows its latest state.
func outputLines(output []byte) []string {
	var lines []string
	for line := range strings.FieldsFuncSeq(ansi.Strip(string(output)), func(r rune) bool { return r == '\n' || r == '\r' }) {
		if line = strings.TrimRight(strings.ReplaceAll(line, "\t", "    "), " "); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// failure adds the output of the failed steps to err.
func (l *buildLog) failure(err error) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, id := range l.order {
		s := l.steps[id]
		// Steps running alongside a failed one are reported as canceled.
		if s.vertex.Error == "" || strings.Contains(s.vertex.Error, context.Canceled.Error()) {
			continue
		}
		lines := outputLines(s.output)
		lines = lines[max(len(lines)-maxBuildLogLines, 0):]
		lines = append(lines, "ERROR: "+s.vertex.Error)
		err = fmt.Errorf("%w\n%s\n%s", err, cmp.Or(s.vertex.Name, string(id)), strings.Join(lines, "\n"))
	}
	return err
}

// captureBuildLog reports the steps of a build as events, and adds the output
// of failed steps to the error returned by run.
func captureBuildLog(build *api.BuildOptions, events api.EventProcessor, run func() error) error {
	if build == nil {
		return run()
	}
	log := newBuildLog(events)
	build.Progress = "rawjson"
	build.Out = log
	if err := run(); err != nil {
		return log.failure(err)
	}
	return nil
}
