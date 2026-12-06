package deviceroute

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"time"
	"unsafe"

	"github.com/tailscale/wf"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const serviceName = "KarnizeDeviceRouter"

func Run(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: karnize router check|service|status|audit")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	dir := filepath.Dir(exe)
	switch args[0] {
	case "service":
		return svc.Run(serviceName, service{dir})
	case "check":
		c, data, err := load(dir, "check")
		if err != nil {
			return err
		}
		if row, ok := physicalInterface(c.Physical); !ok || row.OperStatus != 1 {
			return errors.New("select an active Ethernet or Wi-Fi interface")
		}
		if _, err := applicationID(filepath.Join(dir, "sing-box.exe")); err != nil {
			return err
		}
		if c.Core != "" {
			if _, err := applicationID(c.Core); err != nil {
				return err
			}
		}
		if c.VPN != "" {
			if _, err := applicationID(filepath.Join(dir, "karnize-native.exe")); err != nil {
				return err
			}
			options, err := nativeProfile(c, "check")
			if err != nil {
				return err
			}
			if err := checkEngine(dir, options); err != nil {
				return err
			}
		}
		if err := checkEngine(dir, data); err != nil {
			return fmt.Errorf("TUN profile preflight: %w", err)
		}
		if err := basePolicy(sublayer, true, false); err != nil {
			return fmt.Errorf("WFP preflight: %w", err)
		}
		fmt.Println("Router configuration and WFP preflight passed.")
		return nil
	case "audit":
		runtimeRules, bootRules, err := auditPolicy()
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(struct {
			Runtime int
			Boot    int
		}{runtimeRules, bootRules})
	case "status":
		fmt.Println(Status())
		return nil
	default:
		return errors.New("unknown router command")
	}
}
func load(dir, password string) (Settings, []byte, error) {
	var c Settings
	data, err := os.ReadFile(filepath.Join(dir, "router.json"))
	if err != nil {
		return c, nil, err
	}
	if len(data) > 65536 {
		return c, nil, errors.New("router.json exceeds 64 KiB")
	}
	if err = json.Unmarshal(data, &c); err != nil {
		return c, nil, err
	}
	if c.Core != "" && !filepath.IsAbs(c.Core) {
		return c, nil, errors.New("proxy_executable must be an absolute path")
	}
	if (c.PeerProtocol != 6 && c.PeerProtocol != 17) || c.PeerPort == 0 {
		return c, nil, errors.New("configure the VPN server TCP or UDP protocol and port")
	}
	data, err = profile(c, password)
	if err != nil {
		return c, nil, err
	}
	return c, data, checkEngine(dir, data)
}

func checkEngine(dir string, data []byte) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(dir, "sing-box.exe"), "check", "-c", "stdin")
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(data)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("validate sing-box profile: %w", err)
	}
	return nil
}

type service struct{ dir string }

func (s service) Execute(_ []string, requests <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	status <- svc.Status{State: svc.StartPending, WaitHint: 45000}
	logPath := filepath.Join(s.dir, "router.log")
	if info, err := os.Stat(logPath); err == nil && info.Size() >= 1024*1024 {
		if err := os.Rename(logPath, logPath+".1"); err != nil {
			return false, 1
		}
	}
	log, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return false, 1
	}
	defer log.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ready := make(chan struct{})
	done := make(chan error, 1)
	go func() { done <- s.run(ctx, log, ready) }()
	current := svc.Status{State: svc.StartPending, WaitHint: 45000}
	for {
		select {
		case <-ready:
			ready = nil
			current = svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
			status <- current
		case req := <-requests:
			switch req.Cmd {
			case svc.Stop, svc.Shutdown:
				current = svc.Status{State: svc.StopPending}
				status <- current
				cancel()
			case svc.Interrogate:
				status <- current
			}
		case err := <-done:
			if err != nil && ctx.Err() == nil {
				fmt.Fprintln(log, time.Now(), err)
				return false, 1
			}
			return false, 0
		}
	}
}

func (s service) run(ctx context.Context, log *os.File, ready chan struct{}) error {
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return err
	}
	password := hex.EncodeToString(secret[:])
	c, data, err := load(s.dir, password)
	if err != nil {
		return err
	}
	if _, err := net.InterfaceByName(tunName); err == nil {
		return errors.New("Karnize TUN interface already exists")
	}
	engine := filepath.Join(s.dir, "sing-box.exe")
	physical, ok := physicalInterface(c.Physical)
	if !ok {
		return errors.New("configured physical interface is unavailable")
	}
	if err := lockNetwork(); err != nil {
		return err
	}
	session, err := wf.New(&wf.Options{Name: serviceName, Dynamic: true})
	if err != nil {
		return err
	}
	defer session.Close()
	if err := permitCarrier(session, c, engine, physical.InterfaceLuid); err != nil {
		return err
	}
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(job)
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		return err
	}
	mainEngine, err := startEngine(ctx, job, engine, data)
	if err != nil {
		return err
	}
	defer mainEngine.stop()
	var backend *child
	var backendSession *wf.Session
	var vpnLUID uint64
	var backendRetry time.Time
	var tunLUID uint64
	stopBackend := func() {
		if backend != nil {
			backend.stop()
			backend = nil
		}
		if backendSession != nil {
			backendSession.Close()
			backendSession = nil
		}
		vpnLUID = 0
	}
	defer stopBackend()
	// Wait for this engine's interface. Never grant a bypass by interface name alone.
	deadline := time.After(20 * time.Second)
	poll := time.NewTicker(200 * time.Millisecond)
	defer poll.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-mainEngine.done:
			return fmt.Errorf("routing engine exited: %v", err)
		case <-deadline:
			return errors.New("TUN startup timeout")
		case <-poll.C:
			if ready != nil {
				row, ok := interfaceRow(tunName)
				if !ok || row.OperStatus != 1 {
					continue
				}
				for _, layer := range layers {
					if err := permit(session, layer, "TUN", match(wf.FieldIPLocalInterface, row.InterfaceLuid)); err != nil {
						return err
					}
				}
				tunLUID = row.InterfaceLuid
				close(ready)
				ready = nil
				deadline = nil
			}
			if row, ok := interfaceRow(tunName); !ok || row.InterfaceLuid != tunLUID {
				return errors.New("router TUN interface changed")
			}
			if row, ok := physicalInterface(c.Physical); ok && row.InterfaceLuid != physical.InterfaceLuid {
				return errors.New("configured physical interface changed")
			}
			if c.VPN == "" {
				continue
			}
			row, ok := interfaceRow(c.VPN)
			if !ok || row.OperStatus != 1 || row.InterfaceAndOperStatusFlags&1 != 0 {
				stopBackend()
				continue
			}
			if row.InterfaceLuid == vpnLUID {
				select {
				case <-backend.done:
					stopBackend()
					backendRetry = time.Now().Add(2 * time.Second)
					fmt.Fprintln(log, time.Now(), "VPN egress stopped")

				default:
				}
				continue
			}
			if time.Now().Before(backendRetry) {
				continue
			}
			stopBackend()
			exe := filepath.Join(s.dir, "karnize-native.exe")
			id, err := applicationID(exe)
			if err != nil {
				return err
			}
			backendSession, err = wf.New(&wf.Options{Name: "Karnize native VPN", Dynamic: true})
			if err != nil {
				return err
			}
			for _, layer := range layers {
				if err := permit(backendSession, layer, "native VPN", match(wf.FieldALEAppID, id), match(wf.FieldIPLocalInterface, row.InterfaceLuid)); err != nil {
					return err
				}
			}
			options, err := nativeProfile(c, password)
			if err != nil {
				return err
			}
			backend, err = startEngine(ctx, job, exe, options)
			if err != nil {
				return err
			}
			vpnLUID = row.InterfaceLuid
		}
	}
}

func interfaceRow(name string) (windows.MibIfRow2, bool) {
	var row windows.MibIfRow2
	nic, err := net.InterfaceByName(name)
	if err != nil {
		return row, false
	}
	row.InterfaceIndex = uint32(nic.Index)
	err = windows.GetIfEntry2Ex(0, &row)
	return row, err == nil
}

type child struct {
	cmd  *exec.Cmd
	done chan error
}

func (c child) stop() {
	c.cmd.Process.Kill()
	<-c.done
}
func startEngine(ctx context.Context, job windows.Handle, exe string, data []byte) (*child, error) {
	cmd := exec.CommandContext(ctx, exe, "run", "-c", "stdin")
	cmd.Dir = filepath.Dir(exe)
	cmd.Stdin = bytes.NewReader(data)
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	c := &child{cmd, make(chan error, 1)}
	go func() {
		c.done <- cmd.Wait()
		close(c.done)
	}()
	handle, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(cmd.Process.Pid))
	if err == nil {
		err = windows.AssignProcessToJobObject(job, handle)
		windows.CloseHandle(handle)
	}
	if err != nil {
		c.stop()
		return nil, err
	}
	return c, nil
}

// Status uses query-only access from the desktop application.
func Status() string {
	scm, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return "unknown"
	}
	defer windows.CloseServiceHandle(scm)
	name, _ := windows.UTF16PtrFromString(serviceName)
	h, err := windows.OpenService(scm, name, windows.SERVICE_QUERY_STATUS)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return "off"
	}
	if err != nil {
		return "unknown"
	}
	service := mgr.Service{Handle: h}
	defer service.Close()
	state, err := service.Query()
	if err != nil {
		return "unknown"
	}
	switch state.State {
	case svc.Running:
		return "active"
	case svc.StartPending:
		return "starting"
	case svc.StopPending:
		return "stopping"
	default:
		return "stopped"
	}
}
func physicalInterface(name string) (windows.MibIfRow2, bool) {
	row, ok := interfaceRow(name)
	return row, ok && (row.Type == 6 || row.Type == 71) && row.InterfaceAndOperStatusFlags&1 != 0
}
