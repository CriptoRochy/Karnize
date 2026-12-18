package regional

import "testing"

func TestApplicationListPersistsMultipleSandboxes(t *testing.T) {
	dir := t.TempDir()
	path := `C:\Program Files\Browser\browser.exe`
	first, err := UpdateApplications(dir, Application{Path: `"` + path + `"`, Box: "Karnize"}, false)
	if err != nil || len(first) != 1 || first[0].Path != path {
		t.Fatalf("add quoted path: %v, %v", first, err)
	}
	second, err := UpdateApplications(dir, Application{Path: path, Box: "OtherBox"}, false)
	if err != nil || len(second) != 2 || second[0].ID == second[1].ID {
		t.Fatalf("add second sandbox: %v, %v", second, err)
	}
	if _, err := UpdateApplications(dir, Application{Path: path, Box: "karnize"}, false); err == nil {
		t.Fatal("duplicate path and sandbox were accepted")
	}
	if _, err := UpdateApplications(dir, Application{Path: `"` + path + `" --test`, Box: "Karnize"}, false); err == nil {
		t.Fatal("path containing arguments was accepted")
	}
	entry := first[0]
	entry.ExpectedExit = "8.8.8.8"
	entry.BlockedIPs = "1.1.1.0/24"
	if _, err := UpdateApplications(dir, entry, false); err != nil {
		t.Fatal(err)
	}
	entry.BlockedIPs = "invalid"
	if _, err := UpdateApplications(dir, entry, false); err == nil {
		t.Fatal("invalid destination list was accepted")
	}
	saved, err := ReadApplications(dir)
	if err != nil || len(saved) != 2 || saved[0].ExpectedExit != "8.8.8.8" || saved[0].BlockedIPs != "1.1.1.0/24" || saved[1] != second[1] {
		t.Fatalf("read independent application settings: %v, %v", saved, err)
	}
	if _, err := UpdateApplications(dir, Application{ID: first[0].ID}, true); err != nil {
		t.Fatal(err)
	}
	saved, err = ReadApplications(dir)
	if err != nil || len(saved) != 1 || saved[0].ID != second[1].ID {
		t.Fatalf("open saved application list: %v, %v", saved, err)
	}
}
