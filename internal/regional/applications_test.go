package regional

import "testing"

func TestApplicationListPersistsMultipleSandboxes(t *testing.T) {
	dir := t.TempDir()
	path := `C:\Program Files\Browser\browser.exe`
	first, err := UpdateApplications(dir, "", "", `"`+path+`"`, "Karnize", false)
	if err != nil || len(first) != 1 || first[0].Path != path {
		t.Fatalf("add quoted path: %v, %v", first, err)
	}
	second, err := UpdateApplications(dir, "", "", path, "OtherBox", false)
	if err != nil || len(second) != 2 || second[0].ID == second[1].ID {
		t.Fatalf("add second sandbox: %v, %v", second, err)
	}
	if _, err := UpdateApplications(dir, "", "", path, "karnize", false); err == nil {
		t.Fatal("duplicate path and sandbox were accepted")
	}
	if _, err := UpdateApplications(dir, "", "", `"`+path+`" --test`, "Karnize", false); err == nil {
		t.Fatal("path containing arguments was accepted")
	}
	if _, err := UpdateApplications(dir, first[0].ID, "", "", "", true); err != nil {
		t.Fatal(err)
	}
	saved, err := ReadApplications(dir)
	if err != nil || len(saved) != 1 || saved[0].ID != second[1].ID {
		t.Fatalf("open saved application list: %v, %v", saved, err)
	}
}
