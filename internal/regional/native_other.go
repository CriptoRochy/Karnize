//go:build !windows

package regional

import (
	"context"
	"errors"
	"os"
)

func PickExecutable() (string, error)  { return "", errors.New("the EXE dialog requires Windows") }
func ListSandboxes() ([]string, error) { return nil, errors.New("Sandboxie requires Windows") }
func ConfirmedNativeLaunch(ctx context.Context, target, box string) (NativeResult, error) {
	return NativeResult{}, errors.New("Sandboxie requires Windows")
}

func replaceProfileFile(source, target string) error { return os.Rename(source, target) }

func DiscoverApplications() []Application { return nil }

func sandboxieStarter() (string, error) { return "", errors.New("Sandboxie requires Windows") }

func sandboxieSetup() SetupStatus { return SetupStatus{SandboxieService: "unsupported"} }

func CreateSandbox(context.Context, string, bool) error { return ErrSandboxTool }

func ReadSandboxSnapshot(context.Context, string) (SandboxSnapshot, error) {
	return SandboxSnapshot{}, errors.New("Sandboxie requires Windows")
}

func ConfirmedOfflineLaunch(context.Context, string, string) (NativeResult, error) {
	return NativeResult{}, ErrSandboxWFP
}

func (*HappSandboxes) Launch(context.Context, context.Context, string, string, string, string) (NativeResult, error) {
	return NativeResult{}, ErrSandboxHappFeatures
}

func DiscoverHappProxy(context.Context) (HappDiscovery, error) {
	return HappDiscovery{}, errors.New("Happ discovery requires Windows")
}
