package registry

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// the same lib directory seen at two mount points (e.g. host path vs. /config/lib in a container) must resolve staging dirs written by either side
func TestStagingDirPortableAcrossMountPoints(t *testing.T) {
	root := t.TempDir()
	hostLib := filepath.Join(root, "host", "lib")
	containerLib := filepath.Join(root, "container", "lib")
	if err := os.MkdirAll(filepath.Join(hostLib, "staging", "img"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(containerLib), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(hostLib, containerLib); err != nil {
		t.Fatal(err)
	}

	writer, err := Load(hostLib)
	if err != nil {
		t.Fatal(err)
	}
	if err := writer.RecordExtraction("img", filepath.Join(hostLib, "staging", "img"), "img", "inst", "4.9.0", "jazzy"); err != nil {
		t.Fatal(err)
	}

	raw, _ := os.ReadFile(filepath.Join(hostLib, "registry.json"))
	var data registryData
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	if got := data.Extractions["img"].StagingDir; got != filepath.Join("staging", "img") {
		t.Fatalf("stored staging_dir = %q, want relative path", got)
	}

	reader, err := Load(containerLib)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(containerLib, "staging", "img")
	if got := reader.AllExtractions()["img"].StagingDir; got != want {
		t.Fatalf("resolved staging_dir = %q, want %q", got, want)
	}
	dirs, err := reader.RemoveExtractionsForInstance("inst")
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) != 1 || dirs[0] != want {
		t.Fatalf("dirs to delete = %v, want [%s]", dirs, want)
	}
}

// registries written by older versions hold absolute paths from whichever mount namespace wrote them
func TestLegacyAbsoluteStagingDirIsRebased(t *testing.T) {
	lib := t.TempDir()
	if err := os.MkdirAll(filepath.Join(lib, "staging", "img"), 0755); err != nil {
		t.Fatal(err)
	}
	legacy := `{"extractions":{"img":{"image_id":"img","staging_dir":"/nonexistent/elsewhere/lib/staging/img","payload_id":"img","instance_ids":["inst"]}},"injections":{}}`
	if err := os.WriteFile(filepath.Join(lib, "registry.json"), []byte(legacy), 0644); err != nil {
		t.Fatal(err)
	}
	reg, err := Load(lib)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(lib, "staging", "img")
	if got := reg.AllExtractions()["img"].StagingDir; got != want {
		t.Fatalf("resolved staging_dir = %q, want %q", got, want)
	}
}
