package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	_ "github.com/gravitton/geometry"
	_ "github.com/gravitton/hexagon"
)

type release struct {
	major, minor, patch int
	date                time.Time
	breaking            bool
}

var heading = regexp.MustCompile(`^## \[v(\d+)\.(\d+)\.(\d+)\]\([^)]*\) \((\d{4}-\d{2}-\d{2})\)`)

func main() {
	geometry := releasesOf("github.com/gravitton/geometry")
	hexagon := releasesOf("github.com/gravitton/hexagon")

	first, stable := tagged("github.com/gravitton/geometry@v0.1.0"), find(geometry, 1, 0, 0)
	fmt.Printf("geometry v0.1.0 on %s, %s on %s, %d days later\n", first.Format(time.DateOnly),
		stable, stable.date.Format(time.DateOnly), int(stable.date.Sub(first).Hours()/24))

	after := since(geometry, stable)
	minors := minorsOf(after)
	fmt.Printf("releases after %s: %d, %d of them minor, %d of those with a breaking change: %s\n",
		stable, len(after), len(minors), len(broken(minors)), names(broken(minors)))
	fmt.Printf("  the longest run of minor releases without one: %s\n", names(calmest(minors)))

	from, to := find(minors, 1, 10, 0), find(minors, 1, 18, 0)
	stretch := between(minors, from, to)
	fmt.Printf("  from %s to %s: %d minor releases, %d with a breaking change\n", from, to, len(stretch), len(broken(stretch)))
	late := minorsOf(since(geometry, to))
	fmt.Printf("  since %s: %d minor releases, %d with a breaking change\n", to, len(late), len(broken(late)))

	early := since(hexagon, find(hexagon, 1, 0, 0))[:8]
	fmt.Printf("hexagon, its first %d releases after v1.0.0: %d with a breaking change\n", len(early), len(broken(early)))
}

func tagged(version string) time.Time {
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Time.Format \"2006-01-02\"}}", version).Output()
	if err != nil {
		panic(fmt.Errorf("go list %s: %w", version, err))
	}
	day, err := time.Parse(time.DateOnly, strings.TrimSpace(string(out)))
	if err != nil {
		panic(err)
	}

	return day
}

func releasesOf(module string) []release {
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", module).Output()
	if err != nil {
		panic(fmt.Errorf("go list %s: %w", module, err))
	}
	text, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(out)), "CHANGELOG.md"))
	if err != nil {
		panic(err)
	}

	var releases []release
	for line := range strings.Lines(string(text)) {
		if match := heading.FindStringSubmatch(line); match != nil {
			var r release
			fmt.Sscan(match[1], &r.major)
			fmt.Sscan(match[2], &r.minor)
			fmt.Sscan(match[3], &r.patch)
			r.date, _ = time.Parse(time.DateOnly, match[4])
			releases = append(releases, r)

			continue
		}
		if len(releases) > 0 && (strings.Contains(line, "**breaking**") || strings.HasPrefix(line, "### Breaking")) {
			releases[len(releases)-1].breaking = true
		}
	}

	for i, j := 0, len(releases)-1; i < j; i, j = i+1, j-1 {
		releases[i], releases[j] = releases[j], releases[i]
	}

	return releases
}

func (r release) String() string {
	return fmt.Sprintf("v%d.%d.%d", r.major, r.minor, r.patch)
}

func (r release) same(other release) bool {
	return r.major == other.major && r.minor == other.minor && r.patch == other.patch
}

func find(releases []release, major, minor, patch int) release {
	for _, r := range releases {
		if r.same(release{major: major, minor: minor, patch: patch}) {
			return r
		}
	}

	panic(fmt.Sprintf("no release v%d.%d.%d", major, minor, patch))
}

func since(releases []release, start release) []release {
	for i, r := range releases {
		if r.same(start) {
			return releases[i+1:]
		}
	}

	return nil
}

func between(releases []release, from, to release) []release {
	var result []release
	inside := false
	for _, r := range releases {
		if r.same(from) {
			inside = true
		}
		if inside {
			result = append(result, r)
		}
		if r.same(to) {
			inside = false
		}
	}

	return result
}

func minorsOf(releases []release) []release {
	var result []release
	for _, r := range releases {
		if r.patch == 0 {
			result = append(result, r)
		}
	}

	return result
}

func broken(releases []release) []release {
	var result []release
	for _, r := range releases {
		if r.breaking {
			result = append(result, r)
		}
	}

	return result
}

func calmest(releases []release) []release {
	var best, run []release
	for _, r := range releases {
		if r.breaking {
			run = nil

			continue
		}
		run = append(run, r)
		if len(run) > len(best) {
			best = run
		}
	}

	return best
}

func names(releases []release) string {
	result := make([]string, len(releases))
	for i, r := range releases {
		result[i] = r.String()
	}

	return strings.Join(result, " ")
}
