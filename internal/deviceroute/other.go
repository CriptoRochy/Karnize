//go:build !windows

package deviceroute

import "errors"

func Run([]string) error { return errors.New("device routing requires Windows") }

func Status() string { return "off" }
