package tenant

import (
	"os/exec"
	"runtime"
)

// Browse opens a URL in the default browser; failing to is not an error, since the URL is
// also printed.
func Browse(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		// rundll32 passes the URL through untouched; `cmd /c start` would split it at &.
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if cmd.Start() == nil {
		go cmd.Wait()
	}
}
