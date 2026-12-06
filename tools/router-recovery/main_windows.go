// router-recovery stops Karnize routing services and removes their WFP filters.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/CriptoRochy/Karnize/internal/deviceroute"
	"github.com/tailscale/wf"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

var legacyLayer = wf.SublayerID{Data1: 0x5ca7a226, Data2: 0xe524, Data3: 0x434d, Data4: [8]byte{0xa4, 0x33, 0x72, 0x87, 0x86, 0xc3, 0x96, 0x91}}

func main() {
	apply := len(os.Args) == 2 && os.Args[1] == "--apply"
	remove := len(os.Args) == 2 && os.Args[1] == "--remove-system-router"
	if !apply && !remove {
		fmt.Println("This disables Karnize system routing and removes its blocking filters. Traffic can then use ordinary network routes.")
		fmt.Println("To proceed, run Karnize-Recover.exe --apply in an administrator terminal.")
		return
	}
	if err := recoverNetwork(remove); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Karnize routing filters removed.")
}

func recoverNetwork(remove bool) error {
	if remove {
		return stopRouter("KarnizeDeviceRouter", "Karnize System Router", "Karnize-Router.exe", true)
	}
	// Each service must be stopped before clearing its own policy. A failure
	// in one generation must not prevent recovery of the other.
	return errors.Join(recoverCurrent(), recoverLegacy())
}

func recoverCurrent() error {
	if err := stopRouter("KarnizeDeviceRouter", "Karnize System Router", "Karnize-Router.exe", false); err != nil {
		return fmt.Errorf("disable system router: %w", err)
	}
	if err := deviceroute.Unlock(); err != nil {
		return fmt.Errorf("remove system router policy: %w", err)
	}
	return nil
}

func recoverLegacy() error {
	if err := stopRouter("KarnizeRouter", "Karnize Device Router", "karnize.exe", false); err != nil {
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

func stopRouter(name, directory, executable string, remove bool) error {
	manager, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer manager.Disconnect()
	service, err := manager.OpenService(name)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		if remove {
			return deviceroute.Unlock()
		}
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
	expected := filepath.Join(os.Getenv("ProgramFiles"), directory, executable)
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
			if remove {
				if err := deviceroute.Unlock(); err != nil {
					return err
				}
				return service.Delete()
			}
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
