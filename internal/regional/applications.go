package regional

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type Application struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Path         string `json:"path"`
	Box          string `json:"box"`
	ExpectedExit string `json:"expectedExit,omitempty"`
	BlockedIPs   string `json:"blockedIPs,omitempty"`
}

var applicationsMu sync.Mutex

func readApplications(dir string) ([]Application, error) {
	data, err := os.ReadFile(filepath.Join(dir, "regional-applications.json"))
	if errors.Is(err, os.ErrNotExist) {
		return []Application{}, nil
	}
	if err != nil {
		return nil, err
	}
	var apps []Application
	if err := json.Unmarshal(data, &apps); err != nil {
		return nil, err
	}
	return apps, nil
}

func ReadApplications(dir string) ([]Application, error) {
	applicationsMu.Lock()
	defer applicationsMu.Unlock()
	return readApplications(dir)
}

func UpdateApplications(dir string, entry Application, remove bool) ([]Application, error) {
	applicationsMu.Lock()
	defer applicationsMu.Unlock()
	apps, err := readApplications(dir)
	if err != nil {
		return nil, err
	}
	index := -1
	for i, saved := range apps {
		if saved.ID == entry.ID {
			index = i
			break
		}
	}
	if entry.ID != "" && index < 0 {
		return nil, errors.New("saved application was not found")
	}
	if remove {
		if index < 0 {
			return nil, errors.New("saved application was not found")
		}
		apps = append(apps[:index], apps[index+1:]...)
	} else {
		args, err := NativeArgs(entry.Path, entry.Box)
		if err != nil {
			return nil, err
		}
		entry.Path = args[1]
		entry.Name = strings.TrimSpace(entry.Name)
		if entry.Name == "" {
			entry.Name = entry.Path[strings.LastIndex(entry.Path, "\\")+1:]
		}
		if err := ValidateProfileName(entry.Name); err != nil {
			return nil, err
		}
		entry.ExpectedExit = strings.TrimSpace(entry.ExpectedExit)
		if entry.ExpectedExit != "" {
			ip, err := parseExpectedExit(entry.ExpectedExit)
			if err != nil {
				return nil, err
			}
			entry.ExpectedExit = ip.String()
		}
		entry.BlockedIPs = strings.TrimSpace(entry.BlockedIPs)
		if _, err := parseBlockedDestinations(entry.BlockedIPs); err != nil {
			return nil, err
		}
		if index < 0 && len(apps) >= 100 {
			return nil, errors.New("the application list is full")
		}
		for i, saved := range apps {
			if i != index && strings.EqualFold(saved.Path, entry.Path) && strings.EqualFold(saved.Box, entry.Box) {
				return nil, errors.New("the application is already saved for this sandbox")
			}
		}
		if index < 0 {
			entry.ID = newUUID()
			apps = append(apps, entry)
		} else {
			apps[index] = entry
		}
	}
	data, err := json.Marshal(apps)
	if err != nil {
		return nil, err
	}
	return apps, writeProfileBytes(filepath.Join(dir, "regional-applications.json"), data)
}
