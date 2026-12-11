//go:build !windows && !darwin

package game

func nativeSystemLanguages() []string { return nil }
