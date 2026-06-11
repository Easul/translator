//go:build !linux || !cgo

package main

import "fyne.io/fyne/v2"

func setAlwaysOnTop(window fyne.Window, enabled bool) error {
	return nil
}
