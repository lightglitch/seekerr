package config

import (
	"bytes"
	"errors"
	"reflect"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Upgrade returns the file with the current names of old settings, and without the ones that do
// nothing. The values stay. A file that needs no change comes back as it is. The section "logger" is
// not changed, see fixed.
func (c *Config) Upgrade(file []byte) ([]byte, *Config, error) {
	changed := false
	edited, now, err := c.rewrite(file, func(root *yaml.Node) error {
		changed = modernize(root)
		return nil
	}, c.sameAs)
	if err != nil {
		return nil, nil, err
	}
	if !changed {
		return file, now, nil
	}
	return edited, now, nil
}

// sameAs makes sure that only the names changed.
func (c *Config) sameAs(now *Config) error {
	before, after := *c, *now
	before.Warnings, after.Warnings = nil, nil
	if !reflect.DeepEqual(before, after) {
		return errors.New("this update would also change other settings, so make it in the file")
	}
	return nil
}

// modernize does the same to the file as upgrade does when reading it.
func modernize(root *yaml.Node) bool {
	services, importer := section(root, "services"), section(root, "importer")
	changed := modernizeHTTP(services)
	changed = remove(services, "guessit") || changed
	changed = modernizeRevision(importer) || changed
	for _, name := range []string{"filter", "seriesFilter"} {
		changed = remove(section(importer, name), "revision") || changed
	}
	if lists := section(importer, "lists"); lists != nil {
		for i := 1; i < len(lists.Content); i += 2 {
			list := lists.Content[i]
			changed = remove(list, "guessit") || changed
			changed = remove(section(list, "filter"), "revision") || changed
		}
	}
	return changed
}

// modernizeHTTP renames "resty". The settings that "http" already has win.
func modernizeHTTP(services *yaml.Node) bool {
	old := section(services, "resty")
	if old == nil {
		return false
	}
	remove(old, "debug")
	at := find(services, "http")
	switch {
	case at < 0 && len(old.Content) > 0:
		services.Content[find(services, "resty")].Value = "http"
		return true
	case at >= 0:
		now := section(services, "http")
		if now == nil {
			return false
		}
		for i := 0; i < len(old.Content); i += 2 {
			if find(now, old.Content[i].Value) < 0 {
				now.Content = append(now.Content, old.Content[i], old.Content[i+1])
			}
		}
	}
	return remove(services, "resty")
}

func modernizeRevision(importer *yaml.Node) bool {
	at := find(importer, "revision")
	if at < 0 {
		return false
	}
	if find(importer, "nearMisses") >= 0 {
		return remove(importer, "revision")
	}
	importer.Content[at].Value = "nearMisses"
	return true
}

// find returns the position of a name in a mapping, or -1. Names ignore the case, as when reading.
func find(mapping *yaml.Node, name string) int {
	if mapping == nil || mapping.Kind != yaml.MappingNode {
		return -1
	}
	for i := 0; i < len(mapping.Content); i += 2 {
		if strings.EqualFold(mapping.Content[i].Value, name) {
			return i
		}
	}
	return -1
}

// section returns the mapping with a name, or nil.
func section(mapping *yaml.Node, name string) *yaml.Node {
	at := find(mapping, name)
	if at < 0 || mapping.Content[at+1].Kind != yaml.MappingNode {
		return nil
	}
	return mapping.Content[at+1]
}

func remove(mapping *yaml.Node, name string) bool {
	at := find(mapping, name)
	if at < 0 {
		return false
	}
	mapping.Content = slices.Delete(mapping.Content, at, at+2)
	return true
}

// Upgradable tells if Upgrade can solve some of the warnings.
func (c *Config) Upgradable(file []byte) bool {
	edited, _, err := c.Upgrade(file)
	return err == nil && !bytes.Equal(edited, file)
}
