package regional

import (
	"context"
	"errors"
	"strings"
	"time"
)

var (
	ErrSandboxName   = errors.New("invalid_sandbox_name")
	ErrSandboxExists = errors.New("sandbox_name_exists")
	ErrSandboxTool   = errors.New("sandbox_creation_unavailable")
	ErrSandboxQuery  = errors.New("sandbox_config_unavailable")
	ErrSandboxWrite  = errors.New("sandbox_write_failed")
	ErrSandboxVerify = errors.New("sandbox_creation_unverified")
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

func createSandboxSection(ctx context.Context, name string, run sandboxCommand) error {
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
	settings, err := run(ctx, "query", name)
	if err != nil {
		return ErrSandboxQuery
	}
	if strings.TrimSpace(string(settings)) != "" {
		return ErrSandboxExists
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// Append rather than replacing an existing Enabled value if Sandboxie
	// configuration changes outside Karnize between the query and update.
	if _, err := run(ctx, "append", name, "Enabled", "y"); err != nil {
		return ErrSandboxWrite
	}
	for i := 0; i < 4; i++ {
		boxes, err := run(ctx, "query", "/boxes", "*")
		if err == nil && hasSandboxName(boxes, name) {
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
