package filter

import (
	"path/filepath"
	"strings"
)

// Files фильтрует список файлов по расширениям, языковым расширениям,
// restrict-to и exclude паттернам.
//
// files          — список файлов (относительные пути, как из git ls-tree).
// extensions     — расширения из флага --extensions (например, [".go", ".md"]).
// langExtensions — расширения, полученные из --languages (через configs.ExtensionsForLanguages).
// exclude        — glob-паттерны, исключающие файлы.
// restrictTo     — glob-паттерны, оставляющие только совпавшие файлы.
func Files(
	files []string,
	extensions []string,
	langExtensions []string,
	exclude []string,
	restrictTo []string,
) []string {
	extSet := makeExtSet(extensions)
	langExtSet := makeExtSet(langExtensions)

	var result []string

	for _, f := range files {
		if f == "" {
			continue
		}

		if !matchByExtensions(f, extSet, langExtSet) {
			continue
		}

		if len(restrictTo) > 0 && !matchesAnyPattern(f, restrictTo) {
			continue
		}

		if len(exclude) > 0 && matchesAnyPattern(f, exclude) {
			continue
		}

		result = append(result, f)
	}

	return result
}

func makeExtSet(exts []string) map[string]struct{} {
	if len(exts) == 0 {
		return nil
	}

	set := make(map[string]struct{})

	for _, e := range exts {
		e = strings.TrimSpace(e)
		if e == "" {
			continue
		}

		if !strings.HasPrefix(e, ".") {
			e = "." + e
		}

		set[e] = struct{}{}
	}

	if len(set) == 0 {
		return nil
	}

	return set
}

func matchByExtensions(path string, extSet, langExtSet map[string]struct{}) bool {
	if extSet == nil && langExtSet == nil {
		return true
	}

	matchesExt := true
	matchesLang := true

	if extSet != nil {
		matchesExt = hasAnySuffix(path, extSet)
	}

	if langExtSet != nil {
		matchesLang = hasAnySuffix(path, langExtSet)
	}

	return matchesExt && matchesLang
}

func hasAnySuffix(path string, extSet map[string]struct{}) bool {
	for ext := range extSet {
		if strings.HasSuffix(path, ext) {
			return true
		}
	}

	return false
}

func matchesAnyPattern(path string, patterns []string) bool {
	for _, p := range patterns {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}

		ok, err := filepath.Match(p, path)
		if err != nil {
			continue
		}

		if ok {
			return true
		}
	}

	return false
}
