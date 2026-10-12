package settings

import (
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"

	"github.com/fufikcfg/scheduler/internal/dotenv"
	"github.com/ilyakaznacheev/cleanenv"
)

var loadDotenvOnce sync.Once
var dotenvErr error

func Read(cfg any, section string) error {
	loadDotenvOnce.Do(func() {
		path, err := firstExisting(dotenv.Candidates()...)
		if err != nil {
			dotenvErr = err
			return
		}
		if path == "" {
			return
		}
		dotenvErr = dotenv.Load(path)
	})
	if dotenvErr != nil {
		return fmt.Errorf("load .env: %w", dotenvErr)
	}

	if err := cleanenv.ReadEnv(cfg); err != nil {
		return fmt.Errorf("read env: %w", err)
	}

	xmlPath, err := firstExisting(XMLCandidates()...)
	if err != nil {
		return err
	}
	if xmlPath == "" || section == "" {
		return nil
	}

	values, err := extractSectionValues(xmlPath, section)
	if err != nil {
		return err
	}
	if len(values) == 0 {
		return nil
	}
	if err := applyNonEmpty(cfg, values); err != nil {
		return fmt.Errorf("apply settings.xml <%s>: %w", section, err)
	}
	return nil
}

func extractSectionValues(path, section string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read settings.xml: %w", err)
	}

	var root node
	if err := xml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("parse settings.xml: %w", err)
	}

	target := findSection(root, section)
	if target == nil {
		return nil, nil
	}

	out := make(map[string]string, len(target.Nodes))
	for _, child := range target.Nodes {
		name := child.XMLName.Local
		if name == "" {
			continue
		}
		out[name] = strings.TrimSpace(child.Content)
	}
	return out, nil
}

func applyNonEmpty(cfg any, values map[string]string) error {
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

		fv := v.Field(i)
		if !fv.CanSet() {
			continue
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
		case reflect.Float32, reflect.Float64:
			n, err := strconv.ParseFloat(raw, 64)
			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			fv.SetFloat(n)
		default:
			return fmt.Errorf("%s: unsupported field type %s", name, fv.Kind())
		}
	}
	return nil
}

type node struct {
	XMLName xml.Name
	Attrs   []xml.Attr `xml:",any,attr"`
	Content string     `xml:",chardata"`
	Nodes   []node     `xml:",any"`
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

func firstExisting(paths ...string) (string, error) {
	for _, path := range paths {
		if path == "" {
			continue
		}
		info, err := os.Stat(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return "", err
		}
		if !info.IsDir() {
			return path, nil
		}
	}
	return "", nil
}

func XMLCandidates() []string {
	paths := []string{"settings.xml"}
	if cwd, err := os.Getwd(); err == nil {
		paths = append(paths,
			filepath.Join(cwd, "settings.xml"),
			filepath.Join(cwd, "settings", "settings.xml"),
		)
	}
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		paths = append(paths,
			filepath.Join(exeDir, "settings.xml"),
			filepath.Join(exeDir, "..", "settings.xml"),
			filepath.Join(exeDir, "settings", "settings.xml"),
		)
	}
	return paths
}
