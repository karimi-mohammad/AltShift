//go:build windows

package winplat

import "time"

// CopySelectedText sends Ctrl+C to the foreground window and waits until the
// clipboard changes (i.e. the app actually copied something). It returns the
// copied text. When nothing was copied within timeout it returns ("", false).
func CopySelectedText(timeout time.Duration) (string, bool) {
	seq0 := ClipboardSequence()
	ReleaseModifiers()
	TapKey('C', vkCtrl)
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if ClipboardSequence() != seq0 {
			// Give the source app a moment to finish writing all formats,
			// then read the unicode text (may need a couple of retries).
			for i := 0; i < 5; i++ {
				text, err := GetClipboardText()
				if err == nil && text != "" {
					return text, true
				}
				if err == nil && text == "" {
					// Clipboard changed but contains no text (e.g. image or
					// empty string). Stop waiting for text.
					return "", false
				}
				time.Sleep(15 * time.Millisecond)
			}
			return "", false
		}
		time.Sleep(12 * time.Millisecond)
	}
	return "", false
}

// PasteClipboard sends Ctrl+V to the foreground window, pasting whatever is
// currently on the clipboard.
func PasteClipboard() {
	ReleaseModifiers()
	TapKey('V', vkCtrl)
}
