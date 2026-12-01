//go:build darwin && !nogui

package gui

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>

static void showBehind(void *window) {
	[(NSWindow *)window orderBack:nil];
}
*/
import "C"

import "github.com/wailsapp/wails/v3/pkg/application"

// A restored window joins the window list without taking keyboard focus
// or moving above the user's active app. Called on the main thread.
func showQuietly(w *application.WebviewWindow, maximise bool) {
	if native := w.NativeWindow(); native != nil {
		if maximise {
			maximiseMain(w)
		}
		C.showBehind(native)
		w.ExecJS(pageShownJS)
	}
}

func unhookNoActivate() {}
