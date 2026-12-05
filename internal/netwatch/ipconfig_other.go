//go:build !windows

package netwatch

import "context"

func WatchIPConfig(context.Context, func()) {}
