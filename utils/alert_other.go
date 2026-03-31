//go:build !windows

package utils

import "fmt"

// ShowNativeAlert displays a log message on non-Windows systems.
// It replaces the native Windows alert box.
func ShowNativeAlert(title, message string, isError bool) {
	level := "INFO"
	if isError {
		level = "ERROR"
	}
	fmt.Printf("[%s] %s: %s\n", level, title, message)
}
