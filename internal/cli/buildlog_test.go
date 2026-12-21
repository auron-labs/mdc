package cli

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/docker/compose/v5/pkg/api"
	"github.com/moby/buildkit/client"
)

type recordedEvents struct {
	quietEvents
	last map[string]api.Resource
}

func (r *recordedEvents) On(events ...api.Resource) {
	for _, e := range events {
		r.last[e.ID] = e
	}
}

func TestBuildLog(t *testing.T) {
	events := &recordedEvents{last: map[string]api.Resource{}}
	log := newBuildLog(events)
	send := func(status client.SolveStatus) {
		t.Helper()
		line, err := json.Marshal(status)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := log.Write(line); err != nil {
			t.Fatal(err)
		}
	}
	start := time.Unix(100, 0)
	end := start.Add(1500 * time.Millisecond)

	send(client.SolveStatus{
		Vertexes: []*client.Vertex{
			{Digest: "a", Name: "[1/3] FROM alpine", Started: &start},
			{Digest: "b", Name: "[2/3] RUN make", Started: &start},
			{Digest: "c", Name: "[3/3] COPY . ."},
		},
		Statuses: []*client.VertexStatus{{ID: "sha256:1", Vertex: "a", Current: 1_000_000, Total: 4_000_000}},
		Logs:     []*client.VertexLog{{Vertex: "b", Data: []byte("compiling\r\x1b[32m50%\x1b[0m\n")}},
	})
	if got := events.last["[1/3] FROM alpine"].Details; got != "1MB / 4MB" {
		t.Errorf("transfer details = %q", got)
	}
	if got := events.last["[2/3] RUN make"].Details; got != "50%" {
		t.Errorf("output details = %q", got)
	}
	if _, ok := events.last["[3/3] COPY . ."]; ok {
		t.Error("reported a step that has not started")
	}

	send(client.SolveStatus{Vertexes: []*client.Vertex{
		{Digest: "a", Name: "[1/3] FROM alpine", Started: &start, Completed: &end},
		{Digest: "b", Name: "[2/3] RUN make", Started: &start, Completed: &end, Error: "exit code: 2"},
	}})
	if got := events.last["[1/3] FROM alpine"]; got.Status != api.Done || got.Text != "1.5s" {
		t.Errorf("finished step = %+v", got)
	}

	err := log.failure(errors.New("failed to solve"))
	want := "failed to solve\n[2/3] RUN make\ncompiling\n50%\nERROR: exit code: 2"
	if err.Error() != want {
		t.Errorf("failure = %q, want %q", err, want)
	}
}
