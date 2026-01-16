package translate

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type Translate struct {
	chinese2EnglishMap *map[string]string
	english2ChineseMap *map[string]string
	segmenter          Segmenter
	mu                 sync.RWMutex
}

type Option func(*Translate)

type TranslateMap map[string]string

type Segmenter interface {
	Segment(text string) []string
}

type DefaultSegmenter struct{}

func (s *DefaultSegmenter) Segment(text string) []string {
	return strings.Fields(text)
}

func New(opts ...Option) (*Translate, error) {
	c2e := make(map[string]string)
	e2c := make(map[string]string)

	t := &Translate{
		chinese2EnglishMap: &c2e,
		english2ChineseMap: &e2c,
		segmenter:          &DefaultSegmenter{},
	}

	for _, opt := range opts {
		opt(t)
	}

	if err := t.loadDefaultMappings(); err != nil {
		return nil, fmt.Errorf("failed to load default mappings: %w", err)
	}

	return t, nil
}

func WithCustomChinese2English(mappings TranslateMap) Option {
	return func(t *Translate) {
		t.mu.Lock()
		defer t.mu.Unlock()
		for k, v := range mappings {
			(*t.chinese2EnglishMap)[k] = v
		}
	}
}

func WithCustomEnglish2Chinese(mappings TranslateMap) Option {
	return func(t *Translate) {
		t.mu.Lock()
		defer t.mu.Unlock()
		for k, v := range mappings {
			(*t.english2ChineseMap)[k] = v
		}
	}
}

func WithSegmenter(segmenter Segmenter) Option {
	return func(t *Translate) {
		t.segmenter = segmenter
	}
}

func (t *Translate) loadDefaultMappings() error {
	baseDir, err := t.findModuleRoot()
	if err != nil {
		return fmt.Errorf("failed to find module root: %w", err)
	}

	jsonFiles := []struct {
		path      string
		targetMap *map[string]string
	}{
		{filepath.Join(baseDir, "chinese2english.json"), t.chinese2EnglishMap},
		{filepath.Join(baseDir, "english2chinese.json"), t.english2ChineseMap},
	}

	for _, jsonFile := range jsonFiles {
		if err := t.loadJSONFile(jsonFile.path, jsonFile.targetMap); err != nil {
			if os.IsNotExist(err) {
				fmt.Printf("Warning: JSON file not found: %s\n", jsonFile.path)
			} else {
				return err
			}
		}
	}

	return nil
}

func (t *Translate) findModuleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		goModPath := filepath.Join(dir, "go.mod")
		if _, err := os.Stat(goModPath); err == nil {
			data, err := os.ReadFile(goModPath)
			if err != nil {
				return dir, nil
			}

			if !strings.Contains(string(data), "module github.com/codyrao/game-translate") {
				parentDir := filepath.Dir(dir)
				if parentDir == dir {
					return "", fmt.Errorf("game-translate module not found")
				}
				dir = parentDir
				continue
			}
			return dir, nil
		}

		parentDir := filepath.Dir(dir)
		if parentDir == dir {
			return "", fmt.Errorf("go.mod not found")
		}
		dir = parentDir
	}
}

func (t *Translate) loadJSONFile(filename string, targetMap *map[string]string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	return json.Unmarshal(data, targetMap)
}

func (t *Translate) Chinese2English(text string) (string, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	text = strings.TrimSpace(text)

	if t.isChinese(text) {
		text = strings.ReplaceAll(text, " ", "")
	}

	if translation, ok := (*t.chinese2EnglishMap)[text]; ok {
		return translation, nil
	}

	return text, nil
}

func (t *Translate) English2Chinese(text string) (string, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	text = strings.TrimSpace(text)

	if t.isChinese(text) {
		text = strings.ReplaceAll(text, " ", "")
	}

	if translation, ok := (*t.english2ChineseMap)[text]; ok {
		return translation, nil
	}

	return text, nil
}

func (t *Translate) isChinese(text string) bool {
	for _, r := range text {
		if r >= 0x4E00 && r <= 0x9FFF {
			return true
		}
	}
	return false
}
