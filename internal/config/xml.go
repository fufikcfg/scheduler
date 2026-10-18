package config

import (
	"encoding/xml"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"
)

func applyXMLUnset(path string, cfg *Config) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read settings.xml: %w", err)
	}

	var root node
	if err := xml.Unmarshal(data, &root); err != nil {
		return fmt.Errorf("parse settings.xml: %w", err)
	}

	sections := []struct {
		name string
		dest any
	}{
		{"app", &cfg.App},
		{"db", &cfg.DB},
		{"service", &cfg.Server},
		{"logs", &cfg.Logger},
	}
	for _, section := range sections {
		target := findSection(root, section.name)
		if target == nil {
			continue
		}
		values := sectionValues(target)
		if err := applyUnset(section.dest, values); err != nil {
			return fmt.Errorf("apply settings.xml <%s>: %w", section.name, err)
		}
	}
	return nil
}

func sectionValues(target *node) map[string]string {
	out := make(map[string]string, len(target.Nodes))
	for _, child := range target.Nodes {
		name := child.XMLName.Local
		if name == "" {
			continue
		}
		out[name] = strings.TrimSpace(child.Content)
	}
	return out
}

// applyUnset записывает непустые значения XML только в те поля, для которых
// переменная окружения не задана. К этому моменту .env уже загружен в окружение,
// поэтому приоритет такой: env процесса > .env > settings.xml > env-default.
func applyUnset(cfg any, values map[string]string) error {
	v := reflect.ValueOf(cfg)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return fmt.Errorf("cfg must be a non-nil pointer")
	}
	v = v.Elem()
	if v.Kind() != reflect.Struct {
		return fmt.Errorf("cfg must be a pointer to struct")
	}

	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		xmlTag := field.Tag.Get("xml")
		if xmlTag == "" || xmlTag == "-" {
			continue
		}
		name := strings.Split(xmlTag, ",")[0]
		raw, ok := values[name]
		if !ok || raw == "" {
			continue
		}
		if _, exists := os.LookupEnv(name); exists {
			continue
		}

		fv := v.Field(i)
		if !fv.CanSet() {
			continue
		}
		if err := setField(fv, name, raw); err != nil {
			return err
		}
	}
	return nil
}

func setField(fv reflect.Value, name, raw string) error {
	if fv.Type() == reflect.TypeOf(time.Duration(0)) {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		fv.SetInt(int64(d))
		return nil
	}

	switch fv.Kind() {
	case reflect.String:
		fv.SetString(raw)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		fv.SetInt(n)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		fv.SetUint(n)
	case reflect.Bool:
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		fv.SetBool(b)
	default:
		return fmt.Errorf("%s: unsupported field type %s", name, fv.Kind())
	}
	return nil
}

type node struct {
	XMLName xml.Name
	Content string `xml:",chardata"`
	Nodes   []node `xml:",any"`
}

func findSection(n node, section string) *node {
	if n.XMLName.Local == section {
		return &n
	}
	for i := range n.Nodes {
		if found := findSection(n.Nodes[i], section); found != nil {
			return found
		}
	}
	return nil
}
