package regional

import (
	"context"
	"errors"
	"strings"
	"time"
)

var (
	ErrSandboxName    = errors.New("invalid_sandbox_name")
	ErrSandboxExists  = errors.New("sandbox_name_exists")
	ErrSandboxTool    = errors.New("sandbox_creation_unavailable")
	ErrSandboxQuery   = errors.New("sandbox_config_unavailable")
	ErrSandboxWrite   = errors.New("sandbox_write_failed")
	ErrSandboxVerify  = errors.New("sandbox_creation_unverified")
	ErrSandboxWFP     = errors.New("sandbox_wfp_unavailable")
	ErrSandboxOffline = errors.New("sandbox_offline_unverified")
)

func validNewSandboxName(name string) bool {
	if !boxName.MatchString(name) || len(name) > 32 {
		return false
	}
	lower := strings.ToLower(name)
	for _, prefix := range []string{"usersettings_", "template_", "templatesettings_", "sandboxie_"} {
		if strings.HasPrefix(lower, prefix) {
			return false
		}
	}
	switch lower {
	case "globalsettings", "defaultbox", "con", "aux", "nul", "prn":
		return false
	}
	return !(len(lower) == 4 && (strings.HasPrefix(lower, "com") || strings.HasPrefix(lower, "lpt")) &&
		lower[3] >= '0' && lower[3] <= '9')
}

type sandboxCommand func(context.Context, ...string) ([]byte, error)

func hasSandboxName(names []byte, name string) bool {
	for _, line := range strings.Split(string(names), "\n") {
		if strings.EqualFold(strings.TrimSpace(line), name) {
			return true
		}
	}
	return false
}

type sandboxSetting struct{ key, value string }

var sandboxOfflineSettings = []sandboxSetting{
	{"AllowNetworkAccess", "n"},
	{"BlockNetworkFiles", "y"},
	{"NoSecurityIsolation", "n"},
	{"PromptForInternetAccess", "n"},
}

func verifySandboxOffline(ctx context.Context, name string, run sandboxCommand) error {
	for _, setting := range sandboxOfflineSettings {
		output, err := run(ctx, "query", name, setting.key)
		if err != nil || !strings.EqualFold(strings.TrimSpace(string(output)), setting.value) {
			return ErrSandboxOffline
		}
	}
	return nil
}

func createSandboxSection(ctx context.Context, name string, run sandboxCommand) error {
	return provisionSandbox(ctx, name, false, run, nil)
}

func provisionSandbox(ctx context.Context, name string, offline bool, run sandboxCommand, verifyEffective func() error) error {
	var settings []sandboxSetting
	if offline {
		settings = sandboxOfflineSettings
	}
	if offline {
		check := verifyEffective
		verifyEffective = func() error {
			if err := verifySandboxOffline(ctx, name, run); err != nil {
				return err
			}
			if check != nil {
				return check()
			}
			return nil
		}
	}
	return provisionSandboxSettings(ctx, name, settings, run, verifyEffective)
}

func provisionSandboxSettings(ctx context.Context, name string, settings []sandboxSetting, run sandboxCommand, verifyEffective func() error) error {
	if !validNewSandboxName(name) {
		return ErrSandboxName
	}
	sections, err := run(ctx, "query", "*")
	if err != nil || !hasSandboxName(sections, "GlobalSettings") {
		return ErrSandboxQuery
	}
	if hasSandboxName(sections, name) {
		return ErrSandboxExists
	}
	// The driver query above includes disabled sandboxes. Also check the
	// requested section directly before writing.
	existingSettings, err := run(ctx, "query", name)
	if err != nil {
		return ErrSandboxQuery
	}
	if strings.TrimSpace(string(existingSettings)) != "" {
		return ErrSandboxExists
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(settings) != 0 {
		// Keep the new section disabled until all restrictions can be read back.
		if _, err := run(ctx, "append", name, "Enabled", "n"); err != nil {
			return ErrSandboxWrite
		}
		enabled, err := run(ctx, "query", name, "Enabled")
		if err != nil || !strings.EqualFold(strings.TrimSpace(string(enabled)), "n") {
			return ErrSandboxOffline
		}
		for _, setting := range settings {
			if _, err := run(ctx, "append", name, setting.key, setting.value); err != nil {
				return ErrSandboxWrite
			}
		}
		if verifyEffective != nil {
			if err := verifyEffective(); err != nil {
				return err
			}
		}
		if _, err := run(ctx, "set", name, "Enabled", "y"); err != nil {
			return ErrSandboxWrite
		}
	} else if _, err := run(ctx, "append", name, "Enabled", "y"); err != nil {
		return ErrSandboxWrite
	}
	for i := 0; i < 4; i++ {
		boxes, err := run(ctx, "query", "/boxes", "*")
		if err == nil && hasSandboxName(boxes, name) {
			if verifyEffective != nil {
				return verifyEffective()
			}
			return nil
		}
		if i == 3 {
			break
		}
		select {
		case <-ctx.Done():
			return ErrSandboxVerify
		case <-time.After(150 * time.Millisecond):
		}
	}
	// Some versions of SbieIni exit zero after a rejected update. Never
	// report success based solely on the exit status.
	return ErrSandboxVerify
}
