package mmunobin

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testModulePath = "github.com/cloudboss/unobin-library-gcp"

var minimalGoldenFiles = []string{
	"docs/reference-libraries.json",
	"internal/service/storage/bucket_rsrc.go",
	"reports/storage/bucket.json",
	"service/storage/library.go",
}

func TestRenderMinimalLibraryGoldens(t *testing.T) {
	files := renderMinimalLibraryFiles(t)
	require.Equal(t, minimalGoldenFiles, sortedFileNames(files))

	goldenRoot := filepath.Join("testdata", "golden", "minimal")
	for _, name := range minimalGoldenFiles {
		t.Run(name, func(t *testing.T) {
			goldenPath := filepath.Join(goldenRoot, filepath.FromSlash(name))
			want, err := os.ReadFile(goldenPath)
			require.NoError(t, err)
			got := files[name]
			assert.Equal(t, string(want), string(got))
		})
	}
}

func TestRenderMinimalLibraryDeterministic(t *testing.T) {
	first := t.TempDir()
	second := t.TempDir()

	renderMinimalLibrary(t, first)
	renderMinimalLibrary(t, second)

	firstFiles := readTree(t, first)
	secondFiles := readTree(t, second)
	require.Equal(t, sortedFileNames(firstFiles), sortedFileNames(secondFiles))
	for _, name := range sortedFileNames(firstFiles) {
		assert.Equal(t, firstFiles[name], secondFiles[name], name)
	}
}

func TestRenderedMinimalLibraryCompiles(t *testing.T) {
	dir := t.TempDir()
	renderMinimalLibrary(t, dir)
	writeGeneratedGoMod(t, dir)
	runCommand(t, dir, "gofmt", append([]string{"-w"}, goFiles(t, dir)...)...)
	runCommand(t, dir, "go", "mod", "tidy")
	runCommand(t, dir, "go", "test", "./...")
}

func TestRenderedStorageBucketCRUDRuntime(t *testing.T) {
	dir := t.TempDir()
	renderMinimalLibrary(t, dir)
	writeGeneratedGoMod(t, dir)
	writeGeneratedRuntimeTests(t, dir)
	runCommand(t, dir, "gofmt", append([]string{"-w"}, goFiles(t, dir)...)...)
	runCommand(t, dir, "go", "mod", "tidy")
	runCommand(t, dir, "go", "test", "./internal/service/storage")
}

func renderMinimalLibraryFiles(t *testing.T) map[string][]byte {
	t.Helper()
	files, err := RenderFiles(RenderOptions{
		Module:   testModulePath,
		Products: []Product{storageIRProduct(t)},
	})
	require.NoError(t, err)
	return files
}

func renderMinimalLibrary(t *testing.T, dir string) {
	t.Helper()
	err := RenderLibrary(RenderOptions{
		Module:   testModulePath,
		OutDir:   dir,
		Products: []Product{storageIRProduct(t)},
	})
	require.NoError(t, err)
	copyConfigPackage(t, dir)
	copyTransportPackage(t, dir)
}

func storageIRProduct(t *testing.T) Product {
	t.Helper()
	loaded, err := LoadProducts(LoadOptions{
		MMRoot:   fixtureRoot(),
		Version:  "ga",
		Products: []string{"storage"},
	})
	require.NoError(t, err)
	products, err := BuildIR(loaded)
	require.NoError(t, err)
	require.Len(t, products, 1)
	return products[0]
}

func readTree(t *testing.T, root string) map[string][]byte {
	t.Helper()
	files := make(map[string][]byte)
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		contents, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = contents
		return nil
	})
	require.NoError(t, err)
	return files
}

func sortedFileNames(files map[string][]byte) []string {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func writeGeneratedGoMod(t *testing.T, dir string) {
	t.Helper()
	gomod := []byte(`module github.com/cloudboss/unobin-library-gcp

go 1.26.2

require github.com/cloudboss/unobin v0.0.0

replace github.com/cloudboss/unobin => /home/joseph/code/unobin
`)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), gomod, 0o644))
}

func writeGeneratedRuntimeTests(t *testing.T, dir string) {
	t.Helper()
	source := filepath.Join("testdata", "runtime", "bucket_runtime_test.go")
	target := filepath.Join(dir, "internal", "service", "storage", "bucket_runtime_test.go")
	contents, err := os.ReadFile(source)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(target, contents, 0o644))
}

func copyConfigPackage(t *testing.T, dir string) {
	t.Helper()
	source := filepath.Join("..", "..", "config", "configuration.go")
	target := filepath.Join(dir, "config", "configuration.go")
	require.NoError(t, os.MkdirAll(filepath.Dir(target), 0o755))
	contents, err := os.ReadFile(source)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(target, contents, 0o644))
}

func copyTransportPackage(t *testing.T, dir string) {
	t.Helper()
	sourceRoot := filepath.Join("..", "gcptransport")
	targetRoot := filepath.Join(dir, "internal", "gcptransport")
	err := filepath.WalkDir(sourceRoot, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(sourceRoot, path)
		if err != nil {
			return err
		}
		target := filepath.Join(targetRoot, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		contents, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, contents, 0o644)
	})
	require.NoError(t, err)
}

func goFiles(t *testing.T, root string) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || filepath.Ext(path) != ".go" {
			return nil
		}
		files = append(files, path)
		return nil
	})
	require.NoError(t, err)
	sort.Strings(files)
	return files
}

func runCommand(t *testing.T, dir string, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	if err := cmd.Run(); err != nil {
		t.Fatalf("%s %v failed: %v\n%s", name, args, err, output.String())
	}
}
