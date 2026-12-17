package regional

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestProfileRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "region.json")
	if got, err := Load(path); err != nil || got != Default() {
		t.Fatalf("load defaults: %+v, %v", got, err)
	}
	p := Profile{"de-DE", "Europe/Berlin", &Location{52.52, 13.405}}
	for range 2 {
		if err := Save(path, p); err != nil {
			t.Fatal(err)
		}
	}
	got, err := Load(path)
	if err != nil || !reflect.DeepEqual(got, p) {
		t.Fatalf("round trip: %+v, %v", got, err)
	}
	p.Location.Latitude = 91
	if err := Save(path, p); err == nil {
		t.Fatal("invalid location accepted")
	}
	p = Default()
	p.Timezone = "Local"
	if err := p.Validate(); err == nil {
		t.Fatal("host-dependent time zone accepted")
	}
}

func TestTargets(t *testing.T) {
	for _, target := range []string{"file:///a", "https://user:pass@example.com", "https:///a", "javascript:alert(1)", "https://999.999.999.999/", "https://example.com:99999", "https://example.com:0", "https://example.com:"} {
		if WebURL(target) == nil {
			t.Errorf("accepted %q", target)
		}
	}
	if err := WebURL("https://example.com/a"); err != nil {
		t.Fatal(err)
	}
	if got, err := NativeArgs(`C:\Program Files\App\app.exe`, "Karnize"); err != nil || got[0] != "/box:Karnize" {
		t.Fatalf("valid command rejected: %v, %v", got, err)
	}
	for _, target := range []string{`\\host\share\app.exe`, `C:app.exe`, `C:\app.bat`, `C:\app.exe:payload.exe`} {
		if _, err := NativeArgs(target, "Karnize"); err == nil {
			t.Errorf("accepted %q", target)
		}
	}
	if _, err := NativeArgs(`C:\app.exe`, "/disable_force"); err == nil {
		t.Fatal("accepted box name as switch")
	}
}

func TestStorageKeyChangesWithRegion(t *testing.T) {
	a := Default()
	b := a
	b.Locale = "fr-CA"
	if a.StorageKey() == b.StorageKey() || a.StorageKey() != Default().StorageKey() {
		t.Fatal("storage directory must be stable and depend on the regional settings")
	}
}

func TestCanonicalProfileMigratesLegacyDirectory(t *testing.T) {
	data := t.TempDir()
	old := Default()
	old.Locale = "en_CA"
	previous := filepath.Join(data, "regional-edge", old.legacyStorageKey())
	if err := os.MkdirAll(previous, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(previous, "marker"), []byte("session"), 0o600); err != nil {
		t.Fatal(err)
	}
	variant := old
	variant.Locale = "en-ca"
	if old.StorageKey() != Default().StorageKey() || variant.StorageKey() != old.StorageKey() {
		t.Fatal("equivalent locale tags must share a storage key")
	}
	path := filepath.Join(data, "region.json")
	if err := Save(path, variant); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil || got.Locale != "en-CA" {
		t.Fatalf("load canonical profile: %+v, %v", got, err)
	}
	dir, err := StorageDirectory(data, got)
	if err != nil {
		t.Fatal(err)
	}
	if marker, err := os.ReadFile(filepath.Join(dir, "marker")); err != nil || string(marker) != "session" {
		t.Fatalf("legacy data missing: %q, %v", marker, err)
	}
}

func TestNamedProfilesPreserveExactLegacySession(t *testing.T) {
	dir := t.TempDir()
	old := Default()
	old.Locale = "en_CA"
	path := filepath.Join(dir, "region.json")
	if err := os.WriteFile(path, []byte(`{"locale":"en_CA","timezone":"America/Vancouver"}`), 0600); err != nil {
		t.Fatal(err)
	}
	for _, p := range []Profile{old, Default()} {
		loc := filepath.Join(dir, "regional-edge", p.legacyStorageKey())
		if err := os.MkdirAll(loc, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(loc, "session"), []byte(p.Locale), 0600); err != nil {
			t.Fatal(err)
		}
	}
	list, err := ReadProfiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	current := list.Current()
	if len(list.Items) != 2 || current.Legacy != old.legacyStorageKey() {
		t.Fatalf("wrong migration: %+v", list)
	}
	old.Locale = "de-DE"
	if _, err := UpdateProfiles(dir, "save", current.ID, "Changed", old); err != nil {
		t.Fatal(err)
	}
	list, err = ReadProfiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	if list.Current().ID != current.ID || list.Current().Directory(dir) != current.Directory(dir) {
		t.Fatalf("session changed: %+v", list)
	}
	for _, item := range list.Items {
		if _, err := os.Stat(filepath.Join(item.Directory(dir), "session")); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	newList, err := UpdateProfiles(dir, "create", "", "Clean", Default())
	if err != nil {
		t.Fatal(err)
	}
	if len(newList.Items) != 3 || newList.Current().Legacy != "" {
		t.Fatalf("not independent: %+v", newList)
	}
}
