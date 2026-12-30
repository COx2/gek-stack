//go:build !windows

package sound

func hasDevice() bool { return true }
