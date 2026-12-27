// Package daemon imports the lists on a schedule or on request, one import at a time.
package daemon

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/rs/zerolog"

	"github.com/lightglitch/seekerr/v2/internal/importer"
	"github.com/lightglitch/seekerr/v2/internal/media"
)

// ErrBusy means that an import is already running.
var ErrBusy = errors.New("an import is already running")

// Settings are the ones that the daemon itself uses.
type Settings struct {
	Schedule   string
	NearMisses bool
	Paused     string // why nothing can be imported, or empty
}

// Status is what the daemon is doing.
type Status struct {
	Next    time.Time `json:"next"` // of the schedule, or zero when it is paused
	Running bool      `json:"running"`
	DryRun  bool      `json:"dryRun"`
	Started time.Time `json:"started"`
	List    string    `json:"list"`
	// Done and Total count the items of the list. Total is 0 while reading it.
	Done  int `json:"done"`
	Total int `json:"total"`
}

type request struct {
	importer.Options
	done func([]importer.Result, error)
}

// Daemon runs imports. Only the goroutine of Run uses the importer, because it is not safe for more.
type Daemon struct {
	log      zerolog.Logger
	requests chan request
	changed  chan struct{}

	mu       sync.Mutex // for everything below
	app      *importer.Importer
	settings Settings
	times    cron.Schedule
	status   Status
	busy     bool // also between a request and its start
	stop     context.CancelFunc
}

// New checks the schedule.
func New(app *importer.Importer, log zerolog.Logger, settings Settings) (*Daemon, error) {
	d := &Daemon{log: log, requests: make(chan request, 1), changed: make(chan struct{}, 1)}
	return d, d.Replace(app, settings)
}

// Check returns the times of the schedule.
func (s Settings) Check() (cron.Schedule, error) {
	times, err := cron.ParseStandard(s.Schedule)
	if err != nil {
		return nil, fmt.Errorf("invalid schedule: %w", err)
	}
	if times.Next(time.Now()).IsZero() {
		return nil, fmt.Errorf("the schedule %q never happens", s.Schedule)
	}
	return times, nil
}

// Replace uses another importer and settings from the next import on.
func (d *Daemon) Replace(app *importer.Importer, settings Settings) error {
	times, err := settings.Check()
	if err != nil {
		return err
	}
	d.mu.Lock()
	d.app, d.settings, d.times = app, settings, times
	d.mu.Unlock()
	select {
	case d.changed <- struct{}{}:
	default: // it will notice anyway
	}
	return nil
}

// Status returns what the daemon is doing.
func (d *Daemon) Status() Status {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.status
}

// Start asks for an import now.
func (d *Daemon) Start(options importer.Options) error {
	return d.request(options, func([]importer.Result, error) {})
}

// Add adds one title with the settings of a list, without checking its filter, and waits for it.
func (d *Daemon) Add(ctx context.Context, list string, item media.Item) (importer.Result, error) {
	type answer struct {
		results []importer.Result
		err     error
	}
	done := make(chan answer, 1)
	err := d.request(importer.Options{List: list, Pick: &item}, func(results []importer.Result, err error) { done <- answer{results, err} })
	if err != nil {
		return importer.Result{}, err
	}
	select {
	case <-ctx.Done(): // it goes on without the caller
		return importer.Result{}, ctx.Err()
	case a := <-done:
		if len(a.results) == 0 {
			return importer.Result{}, cmp.Or(a.err, errors.New("nothing was added"))
		}
		return a.results[0], nil
	}
}

func (d *Daemon) request(options importer.Options, done func([]importer.Result, error)) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.settings.Paused != "" {
		return errors.New(d.settings.Paused)
	}
	if d.busy {
		return ErrBusy
	}
	d.busy = true
	d.status = Status{Next: d.status.Next, Running: true, DryRun: options.DryRun, Started: time.Now()}
	options.NearMisses = d.settings.NearMisses
	d.requests <- request{options, done} // has room, because only one can be waiting
	return nil
}

// Stop ends the current import after its current item.
func (d *Daemon) Stop() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.stop != nil {
		d.stop()
	}
}

// Run waits for the schedule and requests until the context ends.
func (d *Daemon) Run(ctx context.Context) error {
	for {
		next := d.schedule()
		timer := time.NewTimer(time.Until(next))
		select {
		case <-ctx.Done():
			timer.Stop()
			d.log.Info().Msg("Stopped.")
			return nil
		case <-d.changed:
		case r := <-d.requests:
			d.run(ctx, r)
		case <-timer.C:
			// A request at the same moment goes first, and this one is then not needed.
			if d.Start(importer.Options{}) == nil {
				d.run(ctx, <-d.requests)
			}
		}
		timer.Stop()
	}
}

func (d *Daemon) schedule() time.Time {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.settings.Paused != "" {
		d.status.Next = time.Time{}
		return time.Now().Add(24 * time.Hour) // Start then refuses it
	}
	next := d.times.Next(time.Now())
	if !next.Equal(d.status.Next) {
		d.status.Next = next
		d.log.Info().Msgf("Next import at %s.", next.Format(time.DateTime))
	}
	return next
}

func (d *Daemon) run(ctx context.Context, r request) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	d.mu.Lock()
	app := d.app
	d.stop = cancel
	d.mu.Unlock()

	app.Progress = func(list string, done, total int) {
		d.mu.Lock()
		d.status.List, d.status.Done, d.status.Total = list, done, total
		d.mu.Unlock()
	}
	results, err := app.Run(ctx, r.Options)
	if err != nil {
		for _, line := range strings.Split(err.Error(), "\n") {
			d.log.Error().Msg(line)
		}
	}
	d.mu.Lock()
	d.status, d.stop, d.busy = Status{Next: d.status.Next}, nil, false
	d.mu.Unlock()
	r.done(results, err)
}
