package regional

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"golang.org/x/text/language"
	_ "time/tzdata"
)

type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type Profile struct {
	Locale   string    `json:"locale"`
	Timezone string    `json:"timezone"`
	Location *Location `json:"location"`
}

// StorageKey keeps cookies and site data separate between regional settings.
func (p Profile) StorageKey() string {
	encoded, _ := json.Marshal(p)
	key := sha256.Sum256(encoded)
	return hex.EncodeToString(key[:16])
}

func Default() Profile {
	return Profile{Locale: "en-CA", Timezone: "America/Vancouver"}
}

func (p Profile) Validate() error {
	tag, err := language.Parse(p.Locale)
	if err != nil || tag == language.Und {
		return errors.New("enter a valid language tag such as en-CA")
	}
	if _, err := time.LoadLocation(p.Timezone); err != nil || p.Timezone == "" || p.Timezone == "Local" {
		return errors.New("enter an IANA time zone such as America/Vancouver")
	}
	if l := p.Location; l != nil && (l.Latitude < -90 || l.Latitude > 90 || l.Longitude < -180 || l.Longitude > 180) {
		return errors.New("latitude must be between −90 and 90 and longitude between −180 and 180")
	}
	return nil
}

func Load(path string) (Profile, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Default(), nil
	}
	var p Profile
	if err != nil {
		return p, err
	}
	if err = json.Unmarshal(data, &p); err != nil {
		return p, err
	}
	return p, p.Validate()
}

func Save(path string, p Profile) error {
	if err := p.Validate(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), "region-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = json.NewEncoder(file).Encode(p)
	closeErr := file.Close()
	if err = errors.Join(err, closeErr); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

func WebURL(target string) error {
	u, err := url.Parse(target)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil {
		return errors.New("enter an HTTP or HTTPS URL without embedded credentials")
	}
	return nil
}

var boxName = regexp.MustCompile(`^[A-Za-z0-9_]{1,32}$`)

func NativeArgs(target, box string) ([]string, error) {
	if !boxName.MatchString(box) {
		return nil, errors.New("enter the name of a Sandboxie box (letters, digits or underscore)")
	}
	if len(target) < 4 || target[1:3] != `:\` ||
		!strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ", rune(target[0])) ||
		!strings.EqualFold(filepath.Ext(target), ".exe") ||
		strings.ContainsAny(target[2:], ":\x00\r\n\"") {
		return nil, errors.New("enter an absolute EXE path on a Windows drive")
	}
	return []string{"/box:" + box, target}, nil
}
