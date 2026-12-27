// Package cache remembers answers for a day, to stay under the limits of free keys.
package cache

import (
	"encoding/json"
	"time"
)

const lifetime = 24 * time.Hour

// Cache has values by key. The zero value is ready to use, by one goroutine at a time. It can be
// saved as JSON.
type Cache[T any] struct {
	entries map[string]entry[T]
	cleaned time.Time
}

type entry[T any] struct {
	Value   T
	Expires time.Time
}

// Get returns a value that is not too old.
func (c *Cache[T]) Get(key string) (value T, ok bool) {
	e, ok := c.entries[key]
	if !ok || !time.Now().Before(e.Expires) {
		return value, false
	}
	return e.Value, true
}

// Put stores a value.
func (c *Cache[T]) Put(key string, value T) {
	if c.entries == nil {
		c.entries = map[string]entry[T]{}
	}
	now := time.Now()
	if now.Sub(c.cleaned) > time.Hour {
		c.clean(now)
	}
	c.entries[key] = entry[T]{value, now.Add(lifetime)}
}

func (c *Cache[T]) clean(now time.Time) {
	for key, e := range c.entries {
		if !now.Before(e.Expires) {
			delete(c.entries, key)
		}
	}
	c.cleaned = now
}

// MarshalJSON leaves old values out.
func (c *Cache[T]) MarshalJSON() ([]byte, error) {
	c.clean(time.Now())
	return json.Marshal(c.entries)
}

// UnmarshalJSON replaces all values.
func (c *Cache[T]) UnmarshalJSON(data []byte) error {
	var entries map[string]entry[T]
	if err := json.Unmarshal(data, &entries); err != nil {
		return err
	}
	c.entries = entries
	return nil
}
