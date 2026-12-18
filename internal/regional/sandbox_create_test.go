package regional

import (
	"context"
	"errors"
	"slices"
	"testing"
)

func TestCreateSandboxSectionChecksPostcondition(t *testing.T) {
	for _, tt := range []struct {
		name      string
		all       string
		settings  string
		enabled   string
		wantError error
		wantWrite bool
	}{
		{name: "duplicate_disabled", all: "GlobalSettings\r\nKarnize_NL\r\n", wantError: ErrSandboxExists},
		{name: "existing_section", all: "GlobalSettings\n", settings: "Enabled\n", wantError: ErrSandboxExists},
		{name: "unreadable_config", wantError: ErrSandboxQuery},
		{name: "unconfirmed_update", all: "GlobalSettings\n", enabled: "OtherBox\n", wantError: ErrSandboxVerify, wantWrite: true},
		{name: "created", all: "GlobalSettings\r\n", enabled: "karnize_nl\r\n", wantWrite: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			wrote := false
			err := createSandboxSection(ctx, "Karnize_NL", func(_ context.Context, args ...string) ([]byte, error) {
				switch {
				case slices.Equal(args, []string{"query", "*"}):
					return []byte(tt.all), nil
				case slices.Equal(args, []string{"query", "Karnize_NL"}):
					return []byte(tt.settings), nil
				case slices.Equal(args, []string{"append", "Karnize_NL", "Enabled", "y"}):
					wrote = true
					return nil, nil
				case slices.Equal(args, []string{"query", "/boxes", "*"}):
					if tt.wantError == ErrSandboxVerify {
						cancel()
					}
					return []byte(tt.enabled), nil
				default:
					t.Fatalf("unexpected command: %v", args)
					return nil, nil
				}
			})
			if !errors.Is(err, tt.wantError) || wrote != tt.wantWrite {
				t.Fatalf("result = %v, write = %t", err, wrote)
			}
		})
	}
}

func TestSandboxCreationRejectsSystemNames(t *testing.T) {
	for _, name := range []string{"", "GlobalSettings", "UserSettings_demo", "DefaultBox", "COM1", "Template_Web", "x/y", "x[y]", "-new"} {
		if validNewSandboxName(name) {
			t.Errorf("accepted reserved or invalid sandbox name %q", name)
		}
	}
	if !validNewSandboxName("Karnize_NL") {
		t.Fatal("rejected valid sandbox name")
	}
}
