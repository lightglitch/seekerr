package daemon

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/lightglitch/seekerr/v2/internal/filter"
	"github.com/lightglitch/seekerr/v2/internal/importer"
	"github.com/lightglitch/seekerr/v2/internal/lists"
	"github.com/lightglitch/seekerr/v2/internal/media"
	"github.com/lightglitch/seekerr/v2/internal/notify"
)

// fake is a library and a list reader that waits until it may continue.
type fake struct {
	importer.Library
	reading chan string
	release chan struct{}
}

func (f *fake) Name() string                                    { return "Radarr" }
func (f *fake) Media() media.Type                               { return media.Movie }
func (f *fake) Connect(context.Context) error                   { return nil }
func (f *fake) Existing(context.Context) ([]media.Item, error)  { return nil, nil }
func (f *fake) Excluded(context.Context) ([]media.Item, error)  { return nil, nil }
func (f *fake) Check(media.Target) error                        { return nil }
func (f *fake) Send(context.Context, notify.Event) (int, error) { return 0, nil }
func (f *fake) Read(ctx context.Context, list lists.List) ([]media.Item, error) {
	f.reading <- list.Name
	select {
	case <-f.release:
		return nil, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (f *fake) app(list string) *importer.Importer {
	return &importer.Importer{
		Logger: zerolog.Nop(), Libraries: []importer.Library{f}, Reader: f, Notifier: f,
		Lists: []importer.List{{List: lists.List{Name: list, Media: []media.Type{media.Movie}}, Filters: map[media.Type]*filter.Filter{}}},
	}
}

func TestDaemon(t *testing.T) {
	f := &fake{reading: make(chan string), release: make(chan struct{})}
	never := Settings{Schedule: "0 0 1 1 *"}
	d, err := New(f.app("one"), zerolog.Nop(), never)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	var wait sync.WaitGroup
	wait.Go(func() { _ = d.Run(ctx) })
	idle := func() {
		t.Helper()
		for range 500 {
			if !d.Status().Running && !d.Status().Next.IsZero() {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("still running")
	}
	idle()

	if err := d.Start(importer.Options{DryRun: true}); err != nil {
		t.Fatal(err)
	}
	if err := d.Start(importer.Options{}); !errors.Is(err, ErrBusy) {
		t.Errorf("got %v", err)
	}
	if got := <-f.reading; got != "one" {
		t.Errorf("got %s", got)
	}
	if s := d.Status(); !s.Running || !s.DryRun || s.List != "one" {
		t.Errorf("got %+v", s)
	}
	// New settings do not disturb the import that is running.
	if err := d.Replace(f.app("two"), never); err != nil {
		t.Fatal(err)
	}
	f.release <- struct{}{}
	idle()
	if err := d.Start(importer.Options{}); err != nil {
		t.Fatal(err)
	}
	if got := <-f.reading; got != "two" {
		t.Errorf("got %s", got)
	}
	d.Stop()
	idle()
	d.Stop() // nothing to stop

	// The schedule still works.
	if err := d.Start(importer.Options{List: "wrong"}); err != nil {
		t.Fatal(err)
	}
	idle()
	cancel()
	wait.Wait()
}

func TestWrongSchedule(t *testing.T) {
	for _, schedule := range []string{"", "x", "0 0 31 2 *"} {
		if _, err := New(nil, zerolog.Nop(), Settings{Schedule: schedule}); err == nil {
			t.Errorf("accepted %q", schedule)
		}
	}
}
