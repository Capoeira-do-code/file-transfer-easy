package publicweb

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/core"
)

func TestManifestAndZipKeepSameNamedFoldersSeparate(t *testing.T) {
	handler, store, _, root := newFixture(t)
	store.Clear()
	var paths []string
	for _, parent := range []string{"enero", "febrero"} {
		folder := filepath.Join(root, parent, "Fotos")
		if err := os.MkdirAll(filepath.Join(folder, "Viaje"), 0700); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"a.jpg", "b.jpg"} {
			if err := os.WriteFile(filepath.Join(folder, "Viaje", name), []byte(parent), 0600); err != nil {
				t.Fatal(err)
			}
		}
		paths = append(paths, folder)
	}
	if _, err := store.AddPaths(paths); err != nil {
		t.Fatal(err)
	}
	response := get(t, handler, "/s/"+testToken+"/api/manifest")
	var m manifest
	if err := json.Unmarshal(response.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	if len(m.Folders) != 2 || m.Folders[0].ID == m.Folders[1].ID || len(m.Files) != 4 {
		t.Fatalf("unexpected folder groups: %+v", m)
	}
	for i, file := range m.Files {
		if file.FolderID != m.Folders[i/2].ID || file.RelativePath != "Viaje/"+file.Name {
			t.Fatalf("file lost its parent or nested path: %+v", file)
		}
	}

	data := get(t, handler, "/s/"+testToken+"/zip").Body.Bytes()
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, file := range archive.File {
		names = append(names, file.Name)
	}
	want := []string{"Fotos/Viaje/a.jpg", "Fotos/Viaje/b.jpg", "Fotos (2)/Viaje/a.jpg", "Fotos (2)/Viaje/b.jpg"}
	if !slices.Equal(names, want) {
		t.Fatalf("got %q, want %q", names, want)
	}
}

func TestArchiveNamesReserveGeneratedNamesAndAvoidWindowsConflicts(t *testing.T) {
	names := newArchiveNames()
	for _, tc := range []struct{ input, want string }{
		{"A.pdf", "A.pdf"},
		{"a (2).pdf", "a (2).pdf"},
		{"a.pdf", "a (3).pdf"},
		{"a (3).pdf", "a (3) (2).pdf"},
		{"CON.txt", "_CON.txt"},
		{"Hoja:1.", "Hoja_1"},
		{"..\\directorio", ".._directorio"},
		{".env", ".env"},
		{".env", ".env (2)"},
		{"Fotos", "Fotos"},
	} {
		if got := names.pathFor(core.Entry{Name: tc.input}); got != tc.want {
			t.Errorf("%q: got %q, want %q", tc.input, got, tc.want)
		}
	}
	file := core.Entry{Folder: "Fotos", OwnerID: "folder", ZipPath: "Fotos/viaje.jpg", Name: "viaje.jpg"}
	if got := names.pathFor(file); got != "Fotos (2)/viaje.jpg" {
		t.Errorf("file and directory collided: %q", got)
	}
}
