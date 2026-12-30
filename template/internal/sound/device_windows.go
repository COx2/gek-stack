package sound

import "golang.org/x/sys/windows"

// hasDevice reports whether there is something to play sound on. Without this check, the game
// can end with an error as soon as it starts on a PC that has no speakers or headphones.
func hasDevice() bool {
	n, _, _ := windows.NewLazySystemDLL("winmm.dll").NewProc("waveOutGetNumDevs").Call()
	return n > 0
}
