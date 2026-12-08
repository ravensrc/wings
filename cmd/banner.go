package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/RavenSRC/Wings/system"
)

const (
	websiteURL = "https://ravensrc.net"
	docsURL    = "https://docs.ravensrc.net/wings/"
	sourceURL  = "https://github.com/RavenSRC/Wings"
)

var bannerArt = []string{
	"██████╗  █████╗ ██╗   ██╗███████╗███╗   ██╗███████╗██████╗  ██████╗",
	"██╔══██╗██╔══██╗██║   ██║██╔════╝████╗  ██║██╔════╝██╔══██╗██╔════╝",
	"██████╔╝███████║██║   ██║█████╗  ██╔██╗ ██║███████╗██████╔╝██║     ",
	"██╔══██╗██╔══██║╚██╗ ██╔╝██╔══╝  ██║╚██╗██║╚════██║██╔══██╗██║     ",
	"██║  ██║██║  ██║ ╚████╔╝ ███████╗██║ ╚████║███████║██║  ██║╚██████╗",
	"╚═╝  ╚═╝╚═╝  ╚═╝  ╚═══╝  ╚══════╝╚═╝  ╚═══╝╚══════╝╚═╝  ╚═╝ ╚═════╝",
}

type colorMode int

const (
	colorNone colorMode = iota
	colorBasic
	colorTrue
)

// detectColorMode honors NO_COLOR, dumb terminals and redirected output.
func detectColorMode() colorMode {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return colorNone
	}
	if fi, err := os.Stdout.Stat(); err != nil || fi.Mode()&os.ModeCharDevice == 0 {
		return colorNone
	}
	if c := os.Getenv("COLORTERM"); c == "truecolor" || c == "24bit" {
		return colorTrue
	}
	return colorBasic
}

// gradient shades a line from violet on the left to cyan on the right.
func gradient(line string) string {
	runes := []rune(line)
	var b strings.Builder
	for i, r := range runes {
		t := float64(i) / float64(max(len(runes)-1, 1))
		fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%dm%c", int(139-105*t), int(92+119*t), int(246-8*t), r)
	}
	b.WriteString("\x1b[0m")
	return b.String()
}

func writeBanner(w io.Writer, version string, mode colorMode) {
	bold, accent, reset := "", "", ""
	if mode != colorNone {
		bold, accent, reset = "\x1b[1m", "\x1b[36m", "\x1b[0m"
	}

	fmt.Fprintln(w)
	for _, line := range bannerArt {
		switch mode {
		case colorTrue:
			line = gradient(line)
		case colorBasic:
			line = accent + line + reset
		}
		fmt.Fprintln(w, "  "+line)
	}
	fmt.Fprintf(w, "\n  %sW I N G S%s  ·  Powering your servers.  ·  %sv%s%s\n\n", bold, reset, bold, strings.TrimPrefix(version, "v"), reset)
	fmt.Fprintf(w, "  Website:  %s\n     Docs:  %s\n   Source:  %s\n\n", websiteURL, docsURL, sourceURL)
}

// printLogo prints the startup banner.
func printLogo() {
	writeBanner(os.Stdout, system.Version, detectColorMode())
}

// versionString is the output of "wings version". The upstream copyright and
// license notice live here.
func versionString(version string, year int) string {
	return fmt.Sprintf(`RavenSRC Wings v%s
Copyright © 2018–%d Dane Everitt & Contributors
RavenSRC: %s

Derived from Pterodactyl Wings and made available under the terms of the
MIT license. The above copyright notice and this permission notice shall be
included in all copies or substantial portions of the Software.
License: %s/blob/develop/LICENSE
`, strings.TrimPrefix(version, "v"), year, websiteURL, sourceURL)
}
