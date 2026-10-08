package settings

import (
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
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

	fragment, err := extractSection(xmlPath, section)
	if err != nil {
		return err
	}
	if fragment == nil {
		return nil
	}
	if err := xml.Unmarshal(fragment, cfg); err != nil {
		return fmt.Errorf("parse settings.xml <%s>: %w", section, err)
	}
	return nil
}

func extractSection(path, section string) ([]byte, error) {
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
	return xml.Marshal(target)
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
