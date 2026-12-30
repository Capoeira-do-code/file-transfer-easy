package publicweb

import (
	"path"
	"strconv"
	"strings"

	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/core"
)

func reservedDeviceName(name string) bool {
	base, _, _ := strings.Cut(name, ".")
	base = strings.ToUpper(strings.TrimRight(base, " "))
	switch base {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return true
	}
	return len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) &&
		base[3] >= '1' && base[3] <= '9'
}

func numberedName(name string, n int, directory bool) string {
	var ext string
	if !directory {
		ext = path.Ext(name)
		if ext == name { // .env is a filename, not an empty stem.
			ext = ""
		}
	}
	return strings.TrimSuffix(name, ext) + " (" + strconv.Itoa(n) + ")" + ext
}

// ZIP recipients may be on Windows even when the sender is not. Sanitize
// each path component separately so a literal backslash never adds a level.
func zipComponent(name string) string {
	name = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 || strings.ContainsRune("/\\:<>\"|?*", r) {
			return '_'
		}
		return r
	}, name)
	name = strings.TrimRight(name, " .")
	if name == "" || reservedDeviceName(name) {
		return "_" + name
	}
	return name
}

// Reserve names for both files and directories, including generated suffixes.
// Directory keys keep distinct selections of e.g. two "Fotos" folders apart.
type archiveNames struct {
	used map[string]int
	dirs map[dirKey]string
}

type dirKey struct{ owner, original string }

func newArchiveNames() archiveNames {
	return archiveNames{used: make(map[string]int), dirs: make(map[dirKey]string)}
}

func (a archiveNames) reserve(parent, name string, directory bool) string {
	name = zipComponent(name)
	base := strings.ToLower(parent + name)
	for n := a.used[base] + 1; ; n++ {
		candidate := name
		if n > 1 {
			candidate = numberedName(name, n, directory)
		}
		full := parent + candidate
		key := strings.ToLower(full)
		if a.used[key] == 0 {
			a.used[key] = 1
			a.used[base] = n
			return full
		}
	}
}

func (a archiveNames) pathFor(entry core.Entry) string {
	var parent string
	if entry.Folder != "" {
		components := append([]string{entry.Folder}, strings.Split(entry.RelativePath(), "/")...)
		var original string
		for _, name := range components[:len(components)-1] {
			original += name + "/"
			key := dirKey{entry.OwnerID, original}
			if a.dirs[key] == "" {
				a.dirs[key] = a.reserve(parent, name, true) + "/"
			}
			parent = a.dirs[key]
		}
	}
	return a.reserve(parent, entry.Name, false)
}
