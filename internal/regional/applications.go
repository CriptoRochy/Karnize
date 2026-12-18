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
	ID   string `json:"id"`
	Name string `json:"name"`
	Path string `json:"path"`
	Box  string `json:"box"`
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

func UpdateApplications(dir, id, name, path, box string, remove bool) ([]Application, error) {
	applicationsMu.Lock()
	defer applicationsMu.Unlock()
	apps, err := readApplications(dir)
	if err != nil {
		return nil, err
	}
	if remove {
		for i, entry := range apps {
			if entry.ID == id {
				apps = append(apps[:i], apps[i+1:]...)
				break
			}
		}
	} else {
		args, err := NativeArgs(path, box)
		if err != nil {
			return nil, err
		}
		path = args[1]
		name = strings.TrimSpace(name)
		if name == "" {
			name = path[strings.LastIndex(path, "\\")+1:]
		}
		if err := ValidateProfileName(name); err != nil {
			return nil, err
		}
		if len(apps) >= 100 {
			return nil, errors.New("the application list is full")
		}
		for _, entry := range apps {
			if strings.EqualFold(entry.Path, path) && strings.EqualFold(entry.Box, box) {
				return nil, errors.New("the application is already saved for this sandbox")
			}
		}
		apps = append(apps, Application{ID: newUUID(), Name: name, Path: path, Box: box})
	}
	data, err := json.Marshal(apps)
	if err != nil {
		return nil, err
	}
	return apps, writeProfileBytes(filepath.Join(dir, "regional-applications.json"), data)
}
