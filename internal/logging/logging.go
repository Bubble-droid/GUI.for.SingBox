// Package logging controls whether backend diagnostics are printed to stdout.
package logging

import (
	"io"
	"log"
	"os"

	"github.com/Bubble-droid/GUI.for.SingBox/internal/build"

	"github.com/wailsapp/wails/v2/pkg/logger"
)

// backendLogger forwards Wails runtime logs to the standard logger, so a
// single switch controls both backend and Wails output.
type backendLogger struct{}

func (backendLogger) Print(message string)   { log.Print(message) }
func (backendLogger) Trace(message string)   { log.Printf("TRACE | %s", message) }
func (backendLogger) Debug(message string)   { log.Printf("DEBUG | %s", message) }
func (backendLogger) Info(message string)    { log.Printf("INFO | %s", message) }
func (backendLogger) Warning(message string) { log.Printf("WARN | %s", message) }
func (backendLogger) Error(message string)   { log.Printf("ERROR | %s", message) }
func (backendLogger) Fatal(message string)   { log.Fatalf("FATAL | %s", message) }

// Configure keeps backend output silent in production unless the persisted
// setting enables it. Development builds always print logs. Enabled logs go to
// stdout so launchers can capture them.
func Configure(enabled bool) logger.Logger {
	if build.Dev || enabled {
		log.SetOutput(os.Stdout)
	} else {
		log.SetOutput(io.Discard)
	}
	return backendLogger{}
}
