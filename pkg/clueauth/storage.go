package clueauth

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/zalando/go-keyring"
)

// ErrNoSession is returned when no session is stored for the given profile.
var ErrNoSession = errors.New("no session stored; run `clue login`")

// Storage abstracts where the encoded session bytes live. Two implementations:
//
//	keychainStorage  — OS keychain (preferred). zalando/go-keyring handles
//	                   macOS Keychain, Linux Secret Service, Windows Credential
//	                   Manager.
//	fileStorage      — fallback for headless Linux/containers/CI where no
//	                   keyring daemon is available. Stores under
//	                   $XDG_CONFIG_HOME/clue/<profile>.json with mode 0600.
type Storage interface {
	Load(profile string) ([]byte, error)
	Save(profile string, blob []byte) error
	Delete(profile string) error
	Name() string
}

// DefaultStorage returns the right storage for this platform/runtime. It tries
// keychain first; if a benign keychain probe fails (no daemon / unsupported),
// it falls back to file storage with a one-time stderr warning.
//
// The probeProfile is used for the test write/delete (anything that won't
// clash with a real profile is fine).
func DefaultStorage() Storage {
	ks := &keychainStorage{}
	if ks.usable() {
		return ks
	}
	return newFileStorage()
}

// ---------- keychain ----------

type keychainStorage struct{}

func (k *keychainStorage) Name() string { return "keychain" }

func (k *keychainStorage) Load(profile string) ([]byte, error) {
	v, err := keyring.Get(KeychainService, profile)
	if err != nil {
		if errors.Is(err, keyring.ErrNotFound) {
			return nil, ErrNoSession
		}
		return nil, fmt.Errorf("keychain read failed: %w", err)
	}
	return []byte(v), nil
}

func (k *keychainStorage) Save(profile string, blob []byte) error {
	return keyring.Set(KeychainService, profile, string(blob))
}

func (k *keychainStorage) Delete(profile string) error {
	err := keyring.Delete(KeychainService, profile)
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return err
	}
	return nil
}

// usable returns true if the keychain backend is functional on this machine.
// On Linux without dbus / a Secret Service daemon, this returns false. We
// detect by writing + deleting a tiny probe value.
func (k *keychainStorage) usable() bool {
	const probe = "_clue_keychain_probe"
	if err := keyring.Set(KeychainService, probe, "1"); err != nil {
		return false
	}
	_ = keyring.Delete(KeychainService, probe)
	return true
}

// ---------- file fallback ----------

type fileStorage struct{ baseDir string }

func newFileStorage() *fileStorage {
	dir := userConfigDir()
	fmt.Fprintf(os.Stderr,
		"clue: no system keyring available, falling back to file storage at %s (mode 0600).\n",
		dir,
	)
	return &fileStorage{baseDir: dir}
}

func (f *fileStorage) Name() string { return "file" }

func (f *fileStorage) path(profile string) string {
	return filepath.Join(f.baseDir, profile+".json")
}

func (f *fileStorage) Load(profile string) ([]byte, error) {
	b, err := os.ReadFile(f.path(profile))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrNoSession
		}
		return nil, err
	}
	return b, nil
}

func (f *fileStorage) Save(profile string, blob []byte) error {
	if err := os.MkdirAll(f.baseDir, 0o700); err != nil {
		return fmt.Errorf("create session dir: %w", err)
	}
	// Write to a temp file then rename — atomic on POSIX.
	tmp, err := os.CreateTemp(f.baseDir, profile+".*.tmp")
	if err != nil {
		return err
	}
	defer func() {
		_ = os.Remove(tmp.Name())
	}()
	if _, err := tmp.Write(blob); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), f.path(profile))
}

func (f *fileStorage) Delete(profile string) error {
	err := os.Remove(f.path(profile))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// userConfigDir returns the per-user config dir for clue. On Linux honors
// $XDG_CONFIG_HOME; on macOS uses ~/Library/Application Support; on Windows
// uses %AppData%.
func userConfigDir() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "clue")
	}
	if d, err := os.UserConfigDir(); err == nil && d != "" {
		return filepath.Join(d, "clue")
	}
	// Last resort.
	if runtime.GOOS == "windows" {
		if app := os.Getenv("APPDATA"); app != "" {
			return filepath.Join(app, "clue")
		}
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "clue")
}
