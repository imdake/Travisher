//go:build !darwin

package main

// setDisplayName 在非 macOS 上无需改进程名。
func setDisplayName(string) {}
