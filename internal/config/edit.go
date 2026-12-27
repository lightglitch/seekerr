package config

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"go.yaml.in/yaml/v3"
)

// Hidden replaces a secret, which never leaves this program.
type Hidden struct {
	Hidden bool   `json:"hidden"`
	Hint   string `json:"hint"` // the part of an address that is not secret
}

// fixed settings cannot be changed with Edit: they decide who can open the page and which files are written.
var fixed = []string{"web", "logger"}

var listName = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// name returns the name of a field in the file.
func name(field reflect.StructField) string {
	switch field.Name {
	case "URL", "HTTP":
		return strings.ToLower(field.Name)
	case "APIKey":
		return "apiKey"
	}
	letters := []rune(field.Name)
	letters[0] = unicode.ToLower(letters[0])
	return string(letters)
}

// Values returns the settings that can be edited by their path, such as "services.radarr.url".
// Filters that are not set are left out.
func (c *Config) Values() map[string]any {
	values := map[string]any{}
	flatten(reflect.ValueOf(*c), "", values)
	for path, value := range values {
		text, _ := value.(string)
		if text == "" {
			continue
		}
		switch prefix, key := path[:strings.LastIndex(path, ".")+1], path[strings.LastIndex(path, ".")+1:]; key {
		case "apiKey", "webhook":
			values[path] = Hidden{Hidden: true}
		case "url":
			kind, _ := values[prefix+"type"].(string)
			if hint, hide := hideURL(text, strings.EqualFold(kind, "rss")); hide {
				values[path] = Hidden{Hidden: true, Hint: hint}
			}
		}
	}
	return values
}

func flatten(v reflect.Value, path string, into map[string]any) {
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			flatten(v.Elem(), path, into)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			field := v.Type().Field(i)
			if field.Tag.Get("mapstructure") == "-" || (path == "" && slices.Contains(fixed, name(field))) {
				continue
			}
			flatten(v.Field(i), strings.TrimPrefix(path+"."+name(field), "."), into)
		}
	case reflect.Map:
		for _, key := range v.MapKeys() {
			flatten(v.MapIndex(key), path+"."+key.String(), into)
		}
	case reflect.Slice:
		if !v.IsNil() {
			into[path] = v.Interface()
		}
	default:
		if d, ok := v.Interface().(time.Duration); ok {
			into[path] = d.String()
			return
		}
		into[path] = v.Interface()
	}
}

var secretParameter = regexp.MustCompile(`(?i)key|token|pass|secret|auth|sig|user|uid|hash`)

// hideURL tells if an address can have a secret. The ones of private feeds often do, anywhere.
func hideURL(text string, feed bool) (hint string, hide bool) {
	u, err := url.Parse(text)
	if err != nil {
		return "", true
	}
	secret := feed || u.User != nil
	for parameter := range u.Query() {
		secret = secret || secretParameter.MatchString(parameter)
	}
	if !secret {
		return "", false
	}
	if u.Host == "" {
		return "", true
	}
	return u.Scheme + "://" + u.Host, true
}

// Locked returns the settings that come from environment variables, with the name of the variable.
func Locked() map[string]string {
	locked := map[string]string{}
	for path := range defaults {
		variable := "SEEKERR_" + strings.ToUpper(strings.ReplaceAll(path, ".", "_"))
		if os.Getenv(variable) != "" {
			locked[path] = variable
		}
	}
	return locked
}

// Edit returns the file with some settings changed, by their path. Nil removes a setting, or a
// whole list. Comments and the other settings stay. A result with mistakes comes with the error.
func (c *Config) Edit(file []byte, changes map[string]any) ([]byte, *Config, error) {
	locked := Locked()
	paths := slices.Sorted(maps.Keys(changes))
	for _, path := range paths {
		if locked[path] != "" {
			return nil, nil, fmt.Errorf("%s is set by the environment variable %s", path, locked[path])
		}
		if err := c.checkChange(path, changes[path]); err != nil {
			return nil, nil, err
		}
	}
	for _, app := range []string{"services.radarr.", "services.sonarr."} {
		// Without this, somebody who can open the page could send the key to another server.
		if _, moved := changes[app+"url"]; moved && changes[app+"url"] != nil && c.hasKey(app) && changes[app+"apiKey"] == nil {
			return nil, nil, fmt.Errorf("enter %sapiKey again to change the address", app)
		}
	}
	return c.rewrite(file, func(root *yaml.Node) error {
		for _, path := range paths {
			if err := change(root, strings.Split(path, "."), changes[path]); err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
		}
		return nil
	}, func(now *Config) error { return c.verify(now, changes) })
}

// rewrite changes the file, and refuses a result that verify does not accept.
func (c *Config) rewrite(file []byte, apply func(root *yaml.Node) error, verify func(now *Config) error) ([]byte, *Config, error) {
	// The library drops empty lines, but not comments.
	file = append(bytes.TrimRight(bytes.ReplaceAll(file, []byte("\r\n"), []byte("\n")), "\n"), '\n')
	marked := blankLine.ReplaceAll(file, []byte(blankMark+"\n"))
	edited, now, err := c.rewriteMarked(marked, apply, verify)
	if err != nil && !bytes.Equal(marked, file) { // such as an empty line inside of a text
		edited, now, err = c.rewriteMarked(file, apply, verify)
	}
	return edited, now, err
}

const blankMark = "#(blank)"

var (
	blankLine = regexp.MustCompile(`(?m)^[ \t]*\n`)
	markLine  = regexp.MustCompile(`(?m)^[ \t]*#\(blank\)$`)
)

func (c *Config) hasKey(app string) bool {
	if app == "services.radarr." {
		return c.Services.Radarr.APIKey != ""
	}
	return c.Services.Sonarr.APIKey != ""
}

func (c *Config) rewriteMarked(file []byte, apply func(root *yaml.Node) error, verify func(now *Config) error) ([]byte, *Config, error) {
	var document yaml.Node
	if err := yaml.Unmarshal(file, &document); err != nil {
		return nil, nil, fmt.Errorf("reading the configuration: %w", err)
	}
	if document.Kind != yaml.DocumentNode || document.Content[0].Kind != yaml.MappingNode {
		return nil, nil, errors.New("the configuration is not a YAML file with settings")
	}
	if err := apply(document.Content[0]); err != nil {
		return nil, nil, err
	}
	var out bytes.Buffer
	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(2)
	if err := errors.Join(encoder.Encode(&document), encoder.Close()); err != nil {
		return nil, nil, err
	}
	edited := markLine.ReplaceAll(out.Bytes(), nil)
	now, err := Parse(c.Path, edited)
	if now == nil {
		return nil, nil, err
	}
	// Such a result must not be used at all: it could send a key to another server.
	if err := verify(now); err != nil {
		return nil, nil, err
	}
	return edited, now, err
}

// verify makes sure that only the wanted settings changed.
func (c *Config) verify(now *Config, changes map[string]any) error {
	before, after := map[string]any{}, map[string]any{}
	flatten(reflect.ValueOf(*c), "", before)
	flatten(reflect.ValueOf(*now), "", after)
	for path := range changes {
		for _, values := range []map[string]any{before, after} {
			maps.DeleteFunc(values, func(key string, _ any) bool {
				return key == path || strings.HasPrefix(key, path+".") || c.isNew(path, key)
			})
		}
	}
	if !reflect.DeepEqual(before, after) || !reflect.DeepEqual(c.Web, now.Web) || c.Logger != now.Logger {
		return errors.New("this change would also change other settings, so make it in the file")
	}
	return nil
}

// isNew tells if a key belongs to a list that a change creates, which also gets default values.
func (c *Config) isNew(path, key string) bool {
	parts := strings.Split(path, ".")
	if len(parts) < 3 || parts[0] != "importer" || parts[1] != "lists" {
		return false
	}
	_, existed := c.Importer.Lists[parts[2]]
	return !existed && strings.HasPrefix(key, strings.Join(parts[:3], ".")+".")
}

// checkChange finds paths that do not exist and values of another type.
func (c *Config) checkChange(path string, value any) error {
	t := reflect.TypeFor[Config]()
	for i, part := range strings.Split(path, ".") {
		if t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
		switch t.Kind() {
		case reflect.Struct:
			field, ok := t.FieldByNameFunc(func(field string) bool { return name(reflect.StructField{Name: field}) == part })
			if !ok || field.Tag.Get("mapstructure") == "-" || (i == 0 && slices.Contains(fixed, part)) {
				return fmt.Errorf("%s cannot be changed here", path)
			}
			t = field.Type
		case reflect.Map:
			if !listName.MatchString(part) {
				return fmt.Errorf("the name %q can only have letters, numbers, - and _", part)
			}
			t = t.Elem()
		default:
			return fmt.Errorf("%s cannot be changed here", path)
		}
	}
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if !accepts(t, value) {
		return fmt.Errorf("%s has a value of the wrong type", path)
	}
	return nil
}

// accepts tells if a value from JSON fits a setting.
func accepts(t reflect.Type, value any) bool {
	switch value := value.(type) {
	case nil:
		return t.Kind() != reflect.Struct || t == reflect.TypeFor[List]()
	case string:
		return t.Kind() == reflect.String || t == reflect.TypeFor[time.Duration]()
	case bool:
		return t.Kind() == reflect.Bool
	case float64:
		return t.Kind() == reflect.Float64 || (t.Kind() == reflect.Int && value == float64(int(value)))
	case []any:
		return t.Kind() == reflect.Slice && !slices.ContainsFunc(value, func(v any) bool { _, text := v.(string); return !text })
	}
	return false
}

// change sets or removes one setting in a mapping. Names ignore the case, as when reading.
func change(mapping *yaml.Node, path []string, value any) error {
	at := -1
	for i := 0; i < len(mapping.Content); i += 2 {
		if strings.EqualFold(mapping.Content[i].Value, path[0]) {
			at = i
		}
	}
	if at < 0 {
		if value == nil {
			return nil
		}
		at = len(mapping.Content)
		mapping.Content = append(mapping.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: path[0]}, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null"})
	}
	if len(path) == 1 {
		if value == nil {
			mapping.Content = slices.Delete(mapping.Content, at, at+2)
			return nil
		}
		return replace(mapping.Content[at+1], value)
	}
	child := mapping.Content[at+1]
	if child.Kind == yaml.AliasNode {
		return errors.New("it uses a YAML alias, so change it in the file")
	}
	if child.Kind == yaml.ScalarNode && (child.Tag == "!!null" || child.Value == "") {
		child.Kind, child.Tag, child.Value, child.Style = yaml.MappingNode, "!!map", "", 0
	}
	if child.Kind != yaml.MappingNode {
		return errors.New("it is not a section in the file")
	}
	return change(child, path[1:], value)
}

// replace changes a value, and keeps its comments and style.
func replace(node *yaml.Node, value any) error {
	var now yaml.Node
	if err := now.Encode(value); err != nil {
		return err
	}
	now.HeadComment, now.LineComment, now.FootComment = node.HeadComment, node.LineComment, node.FootComment
	if node.Kind == now.Kind {
		quoted := yaml.SingleQuotedStyle | yaml.DoubleQuotedStyle
		if now.Kind != yaml.ScalarNode || (now.Tag == "!!str" && node.Style&quoted != 0 && now.Style == 0) {
			now.Style = node.Style
		}
	}
	*node = now
	return nil
}
