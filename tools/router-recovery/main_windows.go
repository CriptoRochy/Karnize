// router-recovery removes the legacy Karnize device router's WFP filters.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/tailscale/wf"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const serviceName = "KarnizeRouter"

var legacyLayer = wf.SublayerID{Data1: 0x5ca7a226, Data2: 0xe524, Data3: 0x434d, Data4: [8]byte{0xa4, 0x33, 0x72, 0x87, 0x86, 0xc3, 0x96, 0x91}}

func main() {
	if len(os.Args) != 2 || os.Args[1] != "--apply" {
		fmt.Println("This disables the legacy Karnize router and removes its blocking filters. Traffic can then use ordinary network routes.")
		fmt.Println("To proceed, run Karnize-Recover.exe --apply in an administrator terminal.")
		return
	}
	if err := recoverNetwork(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Legacy Karnize routing filters removed.")
}

func recoverNetwork() error {
	if err := stopLegacyService(); err != nil {
		return fmt.Errorf("disable legacy router: %w", err)
	}
	session, err := wf.New(nil)
	if err != nil {
		return fmt.Errorf("open Windows Filtering Platform: %w", err)
	}
	defer session.Close()
	return removeRules(session, legacyLayer)
}

func removeRules(session *wf.Session, layer wf.SublayerID) error {
	var failures []error
	for i := uint32(1); i <= 4; i++ {
		id := wf.RuleID(layer)
		id.Data1 += i
		if err := session.DeleteRule(id); err != nil && !errors.Is(err, syscall.Errno(windows.FWP_E_FILTER_NOT_FOUND)) {
			failures = append(failures, fmt.Errorf("remove filter %s: %w", id, err))
		}
	}
	if err := session.DeleteSublayer(layer); err != nil && !errors.Is(err, syscall.Errno(windows.FWP_E_SUBLAYER_NOT_FOUND)) {
		failures = append(failures, fmt.Errorf("remove Karnize sublayer: %w", err))
	}
	return errors.Join(failures...)
}

func stopLegacyService() error {
	manager, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer manager.Disconnect()
	service, err := manager.OpenService(serviceName)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return nil
	}
	if err != nil {
		return err
	}
	defer service.Close()
	cfg, err := service.Config()
	if err != nil {
		return err
	}
	expected := filepath.Join(os.Getenv("ProgramFiles"), "Karnize Device Router", "karnize.exe")
	if !strings.EqualFold(cfg.BinaryPathName, `"`+expected+`" router service`) {
		return errors.New("KarnizeRouter has an unexpected executable path")
	}
	cfg.StartType = mgr.StartDisabled
	if err := service.UpdateConfig(cfg); err != nil {
		return err
	}
	if _, err := service.Control(svc.Stop); err != nil && !errors.Is(err, windows.ERROR_SERVICE_NOT_ACTIVE) &&
		!errors.Is(err, windows.ERROR_SERVICE_CANNOT_ACCEPT_CTRL) {
		return err
	}
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		status, err := service.Query()
		if err != nil {
			return err
		}
		if status.State == svc.Stopped {
			return nil
		}
		if status.State == svc.Running {
			if _, err := service.Control(svc.Stop); err != nil && !errors.Is(err, windows.ERROR_SERVICE_CANNOT_ACCEPT_CTRL) && !errors.Is(err, windows.ERROR_SERVICE_NOT_ACTIVE) {
				return err
			}
		}
		time.Sleep(250 * time.Millisecond)
	}
	return errors.New("KarnizeRouter failed to stop")
}
