//go:build !windows

package main

import "errors"

func currentBox() (string, error) {
	return "", errors.New("Sandboxie verification requires Windows")
}
