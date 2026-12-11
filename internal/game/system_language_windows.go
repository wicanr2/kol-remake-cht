package game

import "syscall"

// https://learn.microsoft.com/windows/win32/api/winnls/nf-winnls-getuserdefaultuilanguage
func nativeSystemLanguages() []string {
	proc := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage")
	value, _, _ := proc.Call()
	if value == 0 {
		return nil
	}
	switch value & 0x3ff {
	case 0x04:
		return []string{"zh"}
	case 0x09:
		return []string{"en"}
	default:
		return []string{"und"}
	}
}
