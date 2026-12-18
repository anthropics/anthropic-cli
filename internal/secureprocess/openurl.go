package secureprocess

import (
	"net/url"
	"os"
	"runtime"
)

// OpenURL hands an http or https URL to the opener of the system, and does not wait for it.
// Every local user can read the URL in the argument list of the opener, so it must be worthless once used.
func OpenURL(rawURL string, env Env) error {
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Scheme != "http" && parsed.Scheme != "https" || parsed.Host == "" {
		return invalid("an http or https URL is expected", "")
	}
	opener, args, dir := "xdg-open", Args{}, "/"
	switch runtime.GOOS {
	case "darwin":
		opener = "/usr/bin/open" // a fixed place on every macOS
	case "windows":
		dir = os.Getenv("SystemRoot")
		// Not cmd /c start, which would parse the URL.
		opener, args = dir+`\System32\rundll32.exe`, args.Literal("url.dll,FileProtocolHandler")
	}
	program, err := programOf(opener)
	if err != nil {
		return err
	}
	vars, err := sessionEnv(env)
	if err != nil {
		return err
	}
	// A session of its own, so Ctrl-C in the terminal does not reach the browser.
	// The opener is never stopped and its exit code is not looked at: on some desktops it becomes the browser.
	_, err = startChild(program, args.Value(parsed.String()), childOptions{env: vars, dir: dir, ownSession: true})
	return err
}
