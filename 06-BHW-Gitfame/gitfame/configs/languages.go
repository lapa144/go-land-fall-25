package configs

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed language_extensions.json
var languageExtensionsJSON []byte

var languageExtensions map[string][]string

func init() {
	var raw []map[string]interface{}
	if err := json.Unmarshal(languageExtensionsJSON, &raw); err != nil {
		panic(fmt.Sprintf("failed to parse embedded language_extensions.json: %v", err))
	}

	languageExtensions = make(map[string][]string)

	for _, obj := range raw {
		nameVal, ok := obj["name"].(string)
		if !ok {
			continue
		}

		name := strings.ToLower(strings.TrimSpace(nameVal))
		if name == "" {
			continue
		}

		extVal, ok := obj["extensions"].([]interface{})
		if !ok {
			continue
		}

		extSet := make(map[string]struct{})
		for _, v := range extVal {
			s, ok := v.(string)
			if !ok {
				continue
			}

			ext := strings.TrimSpace(s)
			if ext == "" {
				continue
			}

			if !strings.HasPrefix(ext, ".") {
				ext = "." + ext
			}

			extSet[ext] = struct{}{}
		}

		if len(extSet) == 0 {
			continue
		}

		exts := make([]string, 0, len(extSet))
		for ext := range extSet {
			exts = append(exts, ext)
		}

		languageExtensions[name] = exts
	}
}

func ExtensionsForLanguages(langs []string) (extensions []string, unknown []string) {
	if len(langs) == 0 {
		return nil, nil
	}

	extSet := make(map[string]struct{})

	for _, lang := range langs {
		if lang == "" {
			continue
		}

		key := strings.ToLower(strings.TrimSpace(lang))

		exts, ok := languageExtensions[key]
		if !ok {
			unknown = append(unknown, lang)
			continue
		}

		for _, ext := range exts {
			ext = strings.TrimSpace(ext)
			if ext == "" {
				continue
			}

			extSet[ext] = struct{}{}
		}
	}

	for ext := range extSet {
		extensions = append(extensions, ext)
	}

	return extensions, unknown
}
