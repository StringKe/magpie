//go:build !darwin && !windows && !nogui

package gui

import "github.com/wailsapp/wails/v3/pkg/application"

// This platform has no background window restore for scheduled updates.
// GTK's usual show asks for focus (#6634).
func showQuietly(w *application.WebviewWindow, _ bool) { showWebview(w) }

func unhookNoActivate() {}
