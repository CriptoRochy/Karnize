package regional

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

type NamedProfile struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Settings Profile `json:"settings"`
	Legacy   string  `json:"legacy,omitempty"`
}

type Profiles struct {
	Revision string         `json:"revision,omitempty"`
	Version  int            `json:"version"`
	Active   string         `json:"active"`
	Items    []NamedProfile `json:"items"`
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

func newUUID() string {
	var id [16]byte
	rand.Read(id[:])
	id[6] = id[6]&0x0f | 0x40
	id[8] = id[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", id[:4], id[4:6], id[6:8], id[8:10], id[10:])
}

func newNamed(name string, p Profile) NamedProfile {
	return NamedProfile{ID: newUUID(), Name: name, Settings: p.canonical()}
}

func ReadProfiles(dir string) (Profiles, error) {
	registryMu.Lock()
	defer registryMu.Unlock()
	return readProfiles(dir)
}

func decodeProfiles(raw []byte) (Profiles, error) {
	var list Profiles
	if err := json.Unmarshal(raw, &list); err != nil {
		return Profiles{}, err
	}
	if list.Version != 1 || list.Current().ID == "" {
		return Profiles{}, errors.New("invalid or unsupported profile registry")
	}
	seen, storage := map[string]bool{}, map[string]bool{}
	for _, p := range list.Items {
		if !profileIDPattern.MatchString(p.ID) || seen[p.ID] || ValidateProfileName(p.Name) != nil || p.Settings.Validate() != nil ||
			p.Legacy != "" && (!legacyKeyPattern.MatchString(p.Legacy) || storage[p.Legacy]) {
			return Profiles{}, errors.New("invalid profile registry entry")
		}
		seen[p.ID] = true
		storage[p.Legacy] = true
	}
	if list.Revision == "" {
		list.Revision = fmt.Sprintf("%x", sha256.Sum256(raw))
	}
	return list, nil
}

var ErrProfileConflict = errors.New("profiles changed in another window; reload before saving")

func profileName(name string) string { return strings.Join(strings.Fields(name), " ") }

// ValidateProfileName checks the normalized name without modifying the registry.
func ValidateProfileName(name string) error {
	name = profileName(name)
	if name == "" {
		return errors.New("enter a profile name")
	}
	if len([]rune(name)) > 80 {
		return errors.New("profile name must be at most 80 characters")
	}
	return nil
}

func nameKey(name string) string { return cases.Fold().String(norm.NFC.String(profileName(name))) }

func profileNameTaken(list Profiles, name, except string) bool {
	for _, item := range list.Items {
		if item.ID != except && nameKey(item.Name) == nameKey(name) {
			return true
		}
	}
	return false
}

func readProfiles(dir string) (Profiles, error) {
	path := filepath.Join(dir, "profiles.json")
	raw, err := os.ReadFile(path)
	if err == nil {
		return decodeProfiles(raw)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return Profiles{}, err
	}

	for _, suffix := range []string{".bak", ".bak.1"} {
		if _, err := os.Stat(path + suffix); err == nil {
			return Profiles{}, errors.New("profile registry missing; restore a backup")
		} else if !errors.Is(err, os.ErrNotExist) {
			return Profiles{}, err
		}
	}
	oldPath := filepath.Join(dir, "region.json")
	settings, err := Load(oldPath)
	if err != nil {
		return Profiles{}, err
	}
	primary := newNamed("Default", settings)
	list := Profiles{Revision: newUUID(), Version: 1, Active: primary.ID, Items: []NamedProfile{primary}}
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

func UpdateProfiles(dir, action, id, name string, p Profile, expected ...string) (Profiles, error) {
	registryMu.Lock()
	defer registryMu.Unlock()
	list, err := readProfiles(dir)
	if err != nil {
		return Profiles{}, err
	}
	if len(expected) > 0 && expected[0] != list.Revision {
		return Profiles{}, ErrProfileConflict
	}
	name = profileName(name)
	if action == "save" || action == "create" || action == "import" || action == "duplicate" {
		if err := ValidateProfileName(name); err != nil {
			return Profiles{}, err
		}
	}
	if action == "create" || action == "import" || action == "duplicate" {
		if err := p.Validate(); err != nil {
			return Profiles{}, err
		}
		if profileNameTaken(list, name, "") {
			if action != "import" {
				return Profiles{}, errors.New("profile name already exists")
			}
			base := []rune(name)
			for suffix := 2; ; suffix++ {
				tail := fmt.Sprintf(" (%d)", suffix)
				name = string(base[:min(len(base), 80-len(tail))]) + tail
				if !profileNameTaken(list, name, "") {
					break
				}
			}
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
				if name != list.Items[index].Name && profileNameTaken(list, name, id) {
					return Profiles{}, errors.New("profile name already exists")
				}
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
	list.Revision = newUUID()
	return list, writeProfiles(filepath.Join(dir, "profiles.json"), list)
}

func writeProfiles(path string, list Profiles) error {
	raw, err := json.Marshal(list)
	if err != nil {
		return err
	}
	if _, err := decodeProfiles(raw); err != nil {
		return err
	}
	if current, err := os.ReadFile(path); err == nil {
		if _, err := decodeProfiles(current); err != nil {
			return err
		}
		if backup, err := os.ReadFile(path + ".bak"); err == nil {
			if _, err := decodeProfiles(backup); err == nil {
				if err := writeProfileBytes(path+".bak.1", backup); err != nil {
					return err
				}
			}
		}
		if err := writeProfileBytes(path+".bak", current); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return writeProfileBytes(path, raw)
}

func RecoverProfiles(dir string) (Profiles, error) {
	registryMu.Lock()
	defer registryMu.Unlock()
	path := filepath.Join(dir, "profiles.json")
	if _, err := readProfiles(dir); err == nil {
		return Profiles{}, errors.New("profile registry is already readable")
	}
	for _, suffix := range []string{".bak", ".bak.1"} {
		backup, err := os.ReadFile(path + suffix)
		if err != nil {
			continue
		}
		list, err := decodeProfiles(backup)
		if err != nil {
			continue
		}
		damaged, err := os.ReadFile(path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return Profiles{}, err
		}
		archive := path + ".damaged-" + time.Now().UTC().Format("20060102T150405.000000000")
		if damaged != nil {
			if err := writeProfileBytes(archive, damaged); err != nil {
				return Profiles{}, err
			}
		}
		list.Revision = newUUID()
		raw, err := json.Marshal(list)
		if err != nil {
			return Profiles{}, err
		}
		return list, writeProfileBytes(path, raw)
	}
	return Profiles{}, errors.New("no valid profile backup is available")
}

func writeProfileBytes(path string, raw []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".profiles-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(raw)
	if err == nil {
		err = tmp.Sync()
	}
	if err = errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return replaceProfileFile(tmp.Name(), path)
}
