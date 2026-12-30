package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestLaunchPathsDoesNotShareExecutableOnReopen(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "file-transfer-easy")
	if err := os.WriteFile(binary, []byte("executable fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{nil, {}, {binary}, {binary, "--flag", ""}} {
		if paths := launchPaths(args, ""); len(paths) != 0 {
			t.Fatalf("reopening shared unexpected paths: %v", paths)
		}
	}
}

func TestLaunchPathsUsesLaunchingInstancesWorkingDirectory(t *testing.T) {
	dir := t.TempDir()
	file, folder := filepath.Join(dir, "nota con ñ.txt"), filepath.Join(dir, "Carpeta de prueba")
	if err := os.WriteFile(file, []byte("file fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(folder, 0700); err != nil {
		t.Fatal(err)
	}
	want := []string{file, folder}
	args := []string{file, filepath.Base(file), filepath.Base(folder), "missing", "--flag"}
	if got := launchPaths(args, dir); !reflect.DeepEqual(got, want) {
		t.Fatalf("paths = %v; want %v", got, want)
	}
	if got := launchPaths([]string{file, folder}, ""); !reflect.DeepEqual(got, []string{folder}) {
		t.Fatalf("absolute paths = %v", got)
	}
}

func TestNativeDropOnlyAcceptsCurrentTokenAndAbsolutePaths(t *testing.T) {
	paths := []string{filepath.Join(t.TempDir(), "café.txt"), filepath.Join(t.TempDir(), "con espacios")}
	data, err := json.Marshal(paths)
	if err != nil {
		t.Fatal(err)
	}
	msg := "fte:drop:test:" + string(data)
	if got := droppedPaths(msg, "test"); !reflect.DeepEqual(got, paths) {
		t.Fatalf("got %v, want %v", got, paths)
	}
	for _, invalid := range []string{msg + "x", "fte:drop:old:" + string(data), "fte:drop:test:[\"..\"]", "fte:drop:test:[null]"} {
		if got := droppedPaths(invalid, "test"); len(got) > 0 {
			t.Fatal("invalid drop", invalid)
		}
	}
}

func TestRejectForeignDropOrigins(t *testing.T) {
	const home = "http://127.0.0.1:12345/"
	origin := &application.OriginInfo{Origin: home, IsMainFrame: true}
	if !trustedDropOrigin(origin, home) {
		t.Fatal("desktop URL rejected")
	}
	origin.TopOrigin = "https://example.com/"
	if trustedDropOrigin(origin, home) || trustedDropOrigin(&application.OriginInfo{Origin: home + "another"}, home) || trustedDropOrigin(nil, home) {
		t.Fatal("unexpected drop origin accepted")
	}
}
