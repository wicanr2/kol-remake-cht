//go:build !windows && !darwin

package main

func nativeSystemLanguages() []string { return nil }
