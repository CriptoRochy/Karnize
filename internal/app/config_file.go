package app

import (
	"bytes"
	"os"
	"time"

	"github.com/CriptoRochy/Karnize/internal/config"
)

// Wait until an editor has finished writing the file before reloading it.
const cfgSettle = 700 * time.Millisecond

func (r *Runner) save(c *config.Config) error {
	r.modMu.Lock()
	defer r.modMu.Unlock()
	err := config.Save(ConfigPath(), c)
	if st, e := os.Stat(ConfigPath()); e == nil {
		r.cfgMod = st.ModTime() // our own write is not an "edit" to reload
	}
	return err
}

func (r *Runner) reloadIfEdited(now time.Time) {
	r.modMu.Lock()
	st, err := os.Stat(ConfigPath())
	if err != nil || st.ModTime().Equal(r.cfgMod) {
		r.modMu.Unlock()
		return
	}
	// Many editors (and PowerShell's Set-Content) truncate the file first and write
	// it after. Read too early and an empty file parses as the defaults - Claude
	// protected, nothing allowed - and everything freezes for a moment. So the file
	// must have been left alone for a bit, and an empty one is never applied.
	if now.Sub(st.ModTime()) < cfgSettle {
		r.modMu.Unlock()
		return // the next poll picks it up
	}
	r.cfgMod = st.ModTime()
	r.modMu.Unlock()
	data, err := os.ReadFile(ConfigPath())
	if err != nil {
		return
	}
	if len(bytes.TrimSpace(data)) == 0 {
		Logf("config.yaml пуст - оставляю прежние настройки")
		return
	}
	c, err := config.Parse(data)
	if err != nil {
		Logf("config.yaml: %v", err)
		if r.OnConfigError != nil {
			r.OnConfigError(err)
		}
		return
	}
	Logf("config.yaml перечитан")
	r.G.SetConfig(now, c)
}
