package cache

import "time"

// Refusal remembers that a service refused a call, such as when its daily limit was reached, so that
// it is not asked again for each title. The zero value is ready to use.
type Refusal struct {
	err   error
	until time.Time
}

// Err returns the refusal, or nil when the service can be asked.
func (r *Refusal) Err() error {
	if time.Now().Before(r.until) {
		return r.err
	}
	return nil
}

// Set stores a refusal for a while and returns it.
func (r *Refusal) Set(err error) error {
	r.err, r.until = err, time.Now().Add(30*time.Minute)
	return err
}
