package regional

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

type NamedProfile struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Settings Profile `json:"settings"`
	Legacy   string  `json:"legacy,omitempty"`
}

type Profiles struct {
	Version int            `json:"version"`
	Active  string         `json:"active"`
	Items   []NamedProfile `json:"items"`
}

var registryMu sync.Mutex
var legacyKeyPattern = regexp.MustCompile(`^[a-f0-9]{32}$`)
var profileIDPattern = regexp.MustCompile(`^[a-f0-9]{8}(?:-[a-f0-9]{4}){3}-[a-f0-9]{12}$`)

func (list Profiles) Current() NamedProfile {
	for _, p := range list.Items {
		if p.ID == list.Active {
			return p
		}
	}
	return NamedProfile{}
}

func (p NamedProfile) Directory(dir string) string {
	if p.Legacy != "" {
		return filepath.Join(dir, "regional-edge", p.Legacy)
	}
	return filepath.Join(dir, "profiles", p.ID, "browser")
}

func newNamed(name string, p Profile) NamedProfile {
	var id [16]byte
	rand.Read(id[:])
	id[6] = id[6]&0x0f | 0x40
	id[8] = id[8]&0x3f | 0x80
	return NamedProfile{ID: fmt.Sprintf("%x-%x-%x-%x-%x", id[:4], id[4:6], id[6:8], id[8:10], id[10:]), Name: name, Settings: p.canonical()}
}

func ReadProfiles(dir string) (Profiles, error) {
	registryMu.Lock()
	defer registryMu.Unlock()
	return readProfiles(dir)
}

func readProfiles(dir string) (Profiles, error) {
	path := filepath.Join(dir, "profiles.json")
	raw, err := os.ReadFile(path)
	if err == nil {
		var list Profiles
		if err := json.Unmarshal(raw, &list); err != nil {
			return Profiles{}, err
		}
		if list.Version != 1 || list.Current().ID == "" {
			return Profiles{}, errors.New("invalid or unsupported profile registry")
		}
		seen, storage := map[string]bool{}, map[string]bool{}
		for _, p := range list.Items {
			if !profileIDPattern.MatchString(p.ID) || seen[p.ID] || p.Settings.Validate() != nil ||
				p.Legacy != "" && (!legacyKeyPattern.MatchString(p.Legacy) || storage[p.Legacy]) {
				return Profiles{}, errors.New("invalid profile registry entry")
			}
			seen[p.ID] = true
			storage[p.Legacy] = true
		}
		return list, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return Profiles{}, err
	}

	oldPath := filepath.Join(dir, "region.json")
	settings, err := Load(oldPath)
	if err != nil {
		return Profiles{}, err
	}
	primary := newNamed("Default", settings)
	list := Profiles{Version: 1, Active: primary.ID, Items: []NamedProfile{primary}}
	// Keep the exact saved spelling first. Preserve every other session as a
	// separate entry. region.json and browser directories serve as rollback data.
	root := filepath.Join(dir, "regional-edge")
	entries, err := os.ReadDir(root)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return Profiles{}, err
	}
	exact := settings.legacyStorageKey()
	for _, entry := range entries {
		if entry.IsDir() && entry.Name() == exact {
			list.Items[0].Legacy = exact
			break
		}
	}
	for _, entry := range entries {
		key := entry.Name()
		if !entry.IsDir() || !legacyKeyPattern.MatchString(key) || key == list.Items[0].Legacy {
			continue
		}
		recovered := newNamed("Recovered "+key[:8], settings)
		recovered.Legacy = key
		list.Items = append(list.Items, recovered)
	}
	return list, writeProfiles(path, list)
}

func UpdateProfiles(dir, action, id, name string, p Profile) (Profiles, error) {
	registryMu.Lock()
	defer registryMu.Unlock()
	list, err := readProfiles(dir)
	if err != nil {
		return Profiles{}, err
	}
	name = strings.TrimSpace(name)
	if len([]rune(name)) > 80 {
		return Profiles{}, errors.New("profile name must be at most 80 characters")
	}
	if action == "create" || action == "import" {
		if name == "" {
			return Profiles{}, errors.New("enter a profile name")
		}
		if err := p.Validate(); err != nil {
			return Profiles{}, err
		}
		item := newNamed(name, p)
		list.Items = append(list.Items, item)
		list.Active = item.ID
	} else {
		index := -1
		for i, item := range list.Items {
			if item.ID == id {
				index = i
				break
			}
		}
		if index < 0 {
			return Profiles{}, errors.New("profile is unavailable; reload the regional panel")
		}
		switch action {
		case "select":
			list.Active = id
		case "save":
			if err := p.Validate(); err != nil {
				return Profiles{}, err
			}
			list.Items[index].Settings = p.canonical()
			if name != "" {
				list.Items[index].Name = name
			}
		case "remove":
			if len(list.Items) == 1 {
				return Profiles{}, errors.New("keep at least one profile")
			}
			list.Items = append(list.Items[:index], list.Items[index+1:]...)
			if list.Active == id {
				list.Active = list.Items[0].ID
			}
		default:
			return Profiles{}, errors.New("unknown profile action")
		}
	}
	return list, writeProfiles(filepath.Join(dir, "profiles.json"), list)
}

func writeProfiles(path string, list Profiles) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".profiles-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	err = json.NewEncoder(tmp).Encode(list)
	if err == nil {
		err = tmp.Sync()
	}
	if err = errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
