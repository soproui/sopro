// Package browser starts a real browser on a URL, for the browser tests and
// the benchmarks. It is engineering tooling, not part of built applications.
package browser

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// openSafariWindow opens url in a window of its own, in front and as wide as
// the one of Chrome. A tab goes to the window that is open, which may be
// narrow or behind another one, where Safari does not paint. It needs the
// permission to control Safari.
func openSafariWindow(url string) error {
	return exec.Command("osascript", "-e", `on run argv
tell application "Safari"
	activate
	make new document
	set bounds of front window to {40, 40, 1320, 940}
	set URL of front document to (item 1 of argv)
end tell
end run`, url).Run()
}

// closeSafariTabs closes the tabs of Safari whose address starts with prefix.
// A failure is not reported: it only leaves a tab open.
func closeSafariTabs(prefix string) {
	exec.Command("osascript", "-e", `on run argv
tell application "Safari"
	repeat with w in windows
		close (every tab of w whose URL starts with (item 1 of argv))
	end repeat
end tell
end run`, prefix).Run()
}

// chromeCandidates are tried in order after $SOPRO_CHROME.
var chromeCandidates = []string{
	"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
	"google-chrome", "google-chrome-stable", "chromium", "chromium-browser",
}

// FindChrome returns the Chrome or Chromium binary to use.
func FindChrome() (string, error) {
	if p := os.Getenv("SOPRO_CHROME"); p != "" {
		return p, nil
	}
	for _, c := range chromeCandidates {
		if strings.Contains(c, "/") {
			if _, err := os.Stat(c); err == nil {
				return c, nil
			}
		} else if p, err := exec.LookPath(c); err == nil {
			return p, nil
		}
	}
	return "", errors.New("Chrome not found: install it or set SOPRO_CHROME")
}

// FindFirefox returns the Firefox binary to use: $SOPRO_FIREFOX, the
// application on macOS, or "firefox" in the PATH.
func FindFirefox() (string, error) {
	if p := os.Getenv("SOPRO_FIREFOX"); p != "" {
		return p, nil
	}
	for _, c := range []string{"/Applications/Firefox.app/Contents/MacOS/firefox", "firefox"} {
		if p, err := exec.LookPath(c); err == nil {
			return p, nil
		}
	}
	return "", errors.New("Firefox not found: install it or set SOPRO_FIREFOX")
}

// Start opens url in the named browser, "chrome" or "firefox" (headless,
// with a throw-away profile) or "safari" (a visible tab, closed at the end where the system allows it), and
// returns a function that stops what can be stopped.
//
// $SOPRO_CHROME_FLAGS adds flags to Chrome, such as --no-sandbox in a
// container.
func Start(name, url string) (stop func(), err error) {
	switch name {
	case "chrome":
		bin, err := FindChrome()
		if err != nil {
			return nil, err
		}
		// Chrome may still be writing to its profile when it is killed, so
		// the directory is removed here and not by a test's TempDir.
		profile, err := os.MkdirTemp("", "sopro-chrome-")
		if err != nil {
			return nil, err
		}
		args := []string{"--headless=new", "--no-first-run", "--no-default-browser-check",
			"--disable-extensions", "--window-size=1280,900", "--user-data-dir=" + profile}
		args = append(args, strings.Fields(os.Getenv("SOPRO_CHROME_FLAGS"))...)
		cmd := exec.Command(bin, append(args, url)...)
		if err := cmd.Start(); err != nil {
			os.RemoveAll(profile)
			return nil, fmt.Errorf("start chrome: %w", err)
		}
		return func() {
			cmd.Process.Kill()
			cmd.Wait()
			os.RemoveAll(profile)
		}, nil
	case "firefox":
		bin, err := FindFirefox()
		if err != nil {
			return nil, err
		}
		profile, err := os.MkdirTemp("", "sopro-firefox-")
		if err != nil {
			return nil, err
		}
		// -no-remote keeps this instance apart from a Firefox the user has open.
		args := []string{"-no-remote", "-profile", profile, "-width", "1280", "-height", "900"}
		if os.Getenv("SOPRO_FIREFOX_WINDOW") == "" {
			args = append(args, "-headless")
		}
		cmd := exec.Command(bin, append(args, url)...)
		if err := cmd.Start(); err != nil {
			os.RemoveAll(profile)
			return nil, fmt.Errorf("start firefox: %w", err)
		}
		return func() {
			cmd.Process.Kill()
			cmd.Wait()
			os.RemoveAll(profile)
		}, nil
	case "safari":
		if openSafariWindow(url) != nil {
			if err := exec.Command("open", "-a", "Safari", url).Run(); err != nil {
				return nil, fmt.Errorf("open safari: %w", err)
			}
		}
		// The tab is closed when the run ends. Left open, it keeps its
		// application alive, and a few hundred of them slow Safari down
		// until a run gets no answer. Closing needs the permission to
		// control Safari; without it the tab stays, as before.
		return func() { closeSafariTabs(url) }, nil
	}
	return nil, fmt.Errorf("unknown browser %q (want chrome, firefox or safari)", name)
}
