// Package daemon imports the lists on a schedule or on request, one import at a time.
package daemon

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/rs/zerolog"

	"github.com/lightglitch/seekerr/v2/internal/importer"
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

// Daemon runs imports. Only the goroutine of Run uses the importer, because it is not safe for more.
type Daemon struct {
	log      zerolog.Logger
	requests chan importer.Options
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
	d := &Daemon{log: log, requests: make(chan importer.Options, 1), changed: make(chan struct{}, 1)}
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
	d.requests <- options // has room, because only one can be waiting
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
		case options := <-d.requests:
			d.run(ctx, options)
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

func (d *Daemon) run(ctx context.Context, options importer.Options) {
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
	if _, err := app.Run(ctx, options); err != nil {
		for _, line := range strings.Split(err.Error(), "\n") {
			d.log.Error().Msg(line)
		}
	}
	d.mu.Lock()
	d.status, d.stop, d.busy = Status{Next: d.status.Next}, nil, false
	d.mu.Unlock()
}
