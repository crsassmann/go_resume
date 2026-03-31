//go:build windows

package utils

import (
	"fmt"

	"github.com/lxn/walk"
)

// ShowNativeAlert displays a native Windows alert message box.
// It runs in a separate goroutine to avoid blocking the main thread.
// Parameters:
//
//	title: The title of the alert box
//	message: The message content
//	isError: If true, shows an error icon; otherwise shows an information icon
func ShowNativeAlert(title, message string, isError bool) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("Recovered from alert panic: %v\n", r)
			}
		}()

		style := walk.MsgBoxIconInformation
		if isError {
			style = walk.MsgBoxIconError
		}

		walk.MsgBox(nil, title, message, style)
	}()
}
