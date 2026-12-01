//go:build darwin && cgo && !nogui

package gui

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

func TestQuietRestoreShowsWindowWithoutActivation(t *testing.T) {
	out, err := runAppKit(t, 15*time.Second, []string{"MAGPIE_TEST_QUIET_RESTORE=1"})
	if strings.Contains(string(out), "quiet restore: no background session") {
		t.Skip("the test app could not start in the background")
	}
	if err != nil || !strings.Contains(string(out), "quiet restore: window open, app inactive") {
		t.Fatalf("quiet restore: %v\n%s", err, out)
	}
}

func init() {
	if os.Getenv("MAGPIE_TEST_QUIET_RESTORE") != "1" {
		return
	}
	app := application.New(application.Options{
		Name: "magpie quiet restore regression",
		Mac:  application.MacOptions{ActivationPolicy: application.ActivationPolicyAccessory},
		Assets: application.AssetOptions{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, "<p>magpie</p>")
		})},
	})
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		go func() {
			defer app.Quit()
			before := application.InvokeSyncWithResult(func() bool { return appFrontmost() })
			if before {
				fmt.Println("quiet restore: no background session")
				return
			}
			w := app.Window.NewWithOptions(application.WebviewWindowOptions{
				Title: "Quiet restore", URL: "/", Hidden: true, Width: 250, Height: 150, Mac: mainMacWindow(),
			})
			h := &host{app: app}
			shown := application.InvokeSyncWithResult(func() bool {
				if w.NativeWindow() == nil || windowOpen(w) {
					return false
				}
				h.reveal(w, true, false)
				return true
			})
			if !shown {
				fmt.Println("quiet restore: expected a hidden window")
				return
			}
			time.Sleep(150 * time.Millisecond)
			application.InvokeSync(func() {
				if windowOpen(w) && !appFrontmost() && !movesToActiveSpace(w) {
					fmt.Println("quiet restore: window open, app inactive")
				} else {
					fmt.Printf("quiet restore: open %v, frontmost %v, moves to active Space %v\n", windowOpen(w), appFrontmost(), movesToActiveSpace(w))
				}
			})
		}()
	})
	if err := app.Run(); err != nil {
		panic(err)
	}
	os.Exit(0)
}
