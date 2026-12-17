package regional

import (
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
	for _, target := range []string{"file:///a", "https://user:pass@example.com", "https:///a", "javascript:alert(1)"} {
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
