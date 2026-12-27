package cache

import (
	"encoding/json"
	"testing"
	"time"
)

func TestCache(t *testing.T) {
	var c Cache[*int]
	if _, ok := c.Get("a"); ok {
		t.Error("an empty cache has a value")
	}
	one := 1
	c.Put("a", &one)
	c.Put("missing", nil) // "not found" is also an answer
	c.Put("old", &one)
	c.entries["old"] = entry[*int]{&one, time.Now().Add(-time.Second)}

	data, err := json.Marshal(&c)
	if err != nil {
		t.Fatal(err)
	}
	var loaded Cache[*int]
	if err := json.Unmarshal(data, &loaded); err != nil {
		t.Fatal(err)
	}
	if len(loaded.entries) != 2 {
		t.Errorf("got %s", data)
	}
	for _, cache := range []*Cache[*int]{&c, &loaded} {
		a, ok := cache.Get("a")
		missing, known := cache.Get("missing")
		_, old := cache.Get("old")
		if !ok || *a != 1 || !known || missing != nil || old {
			t.Errorf("got %v %v, %v %v, %v", a, ok, missing, known, old)
		}
	}
}

func TestOldValuesAreRemoved(t *testing.T) {
	var c Cache[int]
	c.Put("a", 1)
	c.entries["a"] = entry[int]{1, time.Now().Add(-time.Second)}
	c.cleaned = time.Now().Add(-2 * time.Hour)
	c.Put("b", 2)
	if len(c.entries) != 1 {
		t.Errorf("got %v", c.entries)
	}
}
