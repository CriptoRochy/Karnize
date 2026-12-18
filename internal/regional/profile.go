package regional

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"golang.org/x/net/idna"
	"math"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/text/language"
	_ "time/tzdata"
)

type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func (l *Location) UnmarshalJSON(raw []byte) error {
	var coords struct {
		Latitude  *float64 `json:"latitude"`
		Longitude *float64 `json:"longitude"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&coords); err != nil {
		return err
	}
	if coords.Latitude == nil || coords.Longitude == nil {
		return errors.New("both latitude and longitude are required")
	}
	l.Latitude, l.Longitude = *coords.Latitude, *coords.Longitude
	return nil
}

type Profile struct {
	Locale   string    `json:"locale"`
	Timezone string    `json:"timezone"`
	Location *Location `json:"location"`
}

// StorageKey keeps cookies and site data separate between regional settings.
func (p Profile) StorageKey() string {
	return p.canonical().legacyStorageKey()
}

func (p Profile) canonical() Profile {
	if tag, err := language.Parse(p.Locale); err == nil {
		p.Locale = tag.String()
	}
	return p
}

func (p Profile) legacyStorageKey() string {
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
	if l := p.Location; l != nil && (math.IsNaN(l.Latitude) || math.IsNaN(l.Longitude) || l.Latitude < -90 || l.Latitude > 90 || l.Longitude < -180 || l.Longitude > 180) {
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

// Serialize profile replacement and legacy directory selection within Karnize.
var profileFiles sync.Mutex

func StorageDirectory(data string, p Profile) (string, error) {
	profileFiles.Lock()
	defer profileFiles.Unlock()
	return storageDirectory(data, filepath.Join(data, "region.json"), p)
}

func storageDirectory(data, settings string, p Profile) (string, error) {
	root := filepath.Join(data, "regional-edge")
	destination := filepath.Join(root, p.StorageKey())
	if _, err := os.Stat(destination); err == nil {
		return destination, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}

	aliases := []Profile{p}
	if saved, err := Load(settings); err == nil && saved.StorageKey() == p.StorageKey() {
		aliases = append(aliases, saved)
	}
	for _, locale := range []string{
		strings.ToLower(p.canonical().Locale),
		strings.ReplaceAll(p.canonical().Locale, "-", "_"),
		strings.ToLower(strings.ReplaceAll(p.canonical().Locale, "-", "_")),
	} {
		variant := p
		variant.Locale = locale
		aliases = append(aliases, variant)
	}

	// Move only one legacy directory. Leave other variants untouched.
	for _, alias := range aliases {
		legacy := filepath.Join(root, alias.legacyStorageKey())
		if legacy == destination {
			continue
		}
		if _, err := os.Stat(legacy); errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return "", err
		}
		if err := os.Rename(legacy, destination); err != nil {
			return "", err
		}
		break
	}
	return destination, nil
}

func Save(path string, p Profile) error {
	if err := p.Validate(); err != nil {
		return err
	}
	profileFiles.Lock()
	defer profileFiles.Unlock()
	if _, err := storageDirectory(filepath.Dir(path), path, p); err != nil {
		return err
	}
	p = p.canonical()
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
	if port := u.Port(); port != "" || strings.HasSuffix(u.Host, ":") {
		if n, err := strconv.ParseUint(port, 10, 16); err != nil || n == 0 {
			return errors.New("website port must be between 1 and 65535")
		}
	}
	host := u.Hostname()
	if addr, err := netip.ParseAddr(host); err == nil {
		if addr.Zone() != "" {
			return errors.New("IPv6 zone identifiers are not supported")
		}
	} else {
		ascii, err := idna.Lookup.ToASCII(host)
		parts := strings.Split(strings.TrimSuffix(ascii, "."), ".")
		if err != nil || ascii == "" || strings.HasPrefix(u.Host, "[") || numericURLLabel(parts[len(parts)-1]) {
			return errors.New("invalid website hostname")
		}
	}
	return nil
}

func numericURLLabel(label string) bool {
	if label == "" {
		return true
	}
	if strings.Trim(label, "0123456789") == "" {
		return true
	}
	return strings.HasPrefix(strings.ToLower(label), "0x") && strings.Trim(strings.ToLower(label[2:]), "0123456789abcdef") == ""
}

var boxName = regexp.MustCompile(`^[A-Za-z0-9_]{1,32}$`)

func NativeArgs(target, box string) ([]string, error) {
	target = strings.TrimSpace(target)
	if len(target) >= 2 && target[0] == '"' && target[len(target)-1] == '"' {
		target = target[1 : len(target)-1]
	}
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
