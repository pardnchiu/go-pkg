package filesystem

import (
	_ "embed"
	"encoding/json"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"golang.org/x/text/cases"
)

type SensitiveDic struct {
	Dirs       []string `json:"dirs"`
	Files      []string `json:"files"`
	Prefixes   []string `json:"prefixes"`
	Extensions []string `json:"extensions"`
}

//go:embed jsons/sensitive_path.json
var sensitiveDicRaw []byte

var sensitiveDic = func() SensitiveDic {
	var dic SensitiveDic
	if err := json.Unmarshal(sensitiveDicRaw, &dic); err != nil {
		panic("[Internal] jsons/sensitive_path.json: " + err.Error())
	}
	return dic
}()

func IsSensitive(path string, extra ...SensitiveDic) bool {
	path = filepath.Clean(strings.TrimSpace(path))
	if path == "" || path == "." {
		return false
	}

	paths := []string{path}
	if runtime.GOOS == "darwin" && filepath.IsAbs(path) {
		if real, err := RealPath(path); err == nil && real != path {
			paths = append(paths, real)
		}
	}

	for _, list := range append([]SensitiveDic{sensitiveDic}, extra...) {
		if slices.ContainsFunc(paths, list.match) {
			return true
		}
	}
	return false
}

func foldName(name string) string {
	if runtime.GOOS != "darwin" {
		return name
	}
	return cases.Fold().String(name)
}

func (l SensitiveDic) match(path string) bool {
	path = foldName(path)
	same := func(name string) func(string) bool {
		return func(one string) bool { return foldName(one) == name }
	}
	for segment := range strings.SplitSeq(path, string(filepath.Separator)) {
		if slices.ContainsFunc(l.Dirs, same(segment)) {
			return true
		}
	}

	base := filepath.Base(path)
	if slices.ContainsFunc(l.Files, same(base)) {
		return true
	}
	if slices.ContainsFunc(l.Prefixes, func(p string) bool { return strings.HasPrefix(base, foldName(p)) }) {
		return true
	}
	return slices.Contains(l.Extensions, strings.ToLower(filepath.Ext(base)))
}
