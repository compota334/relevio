package handoff

import (
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	versionURL     = "https://raw.githubusercontent.com/compota334/relevio/main/VERSION"
	versionTimeout = 5 * time.Second
	versionBytes   = 64 << 10
)

var bareVersion = regexp.MustCompile(`(?m)^[0-9]+\.[0-9]+\.[0-9]+$`)

// publishedVersion is the newest relevio there is, or "" when it cannot be told.
// Whatever else the network answers is dropped here, before an agent reads it.
func publishedVersion() string {
	address := os.Getenv("RELEVIO_VERSION_URL")
	if address == "" {
		address = versionURL
	}
	body, err := download(address)
	if err != nil {
		return ""
	}
	defer body.Close()
	content, _ := io.ReadAll(io.LimitReader(body, versionBytes))
	return bareVersion.FindString(string(content))
}

func download(address string) (io.ReadCloser, error) {
	if u, err := url.Parse(address); err == nil && u.Scheme == "file" {
		return os.Open(fileOfURL(runtime.GOOS, u.Path))
	}
	// The default transport goes through the proxy the environment names.
	client := http.Client{Timeout: versionTimeout}
	answer, err := client.Get(address)
	if err != nil {
		return nil, err
	}
	if answer.StatusCode != http.StatusOK {
		answer.Body.Close()
		return nil, os.ErrNotExist
	}
	return answer.Body, nil
}

// fileOfURL: file:///C:/x names C:/x, with no slash in front.
func fileOfURL(system, path string) string {
	if system == "windows" && len(path) > 2 && path[0] == '/' && path[2] == ':' {
		return path[1:]
	}
	return path
}

// older compares two bare versions, number by number.
func older(a, b string) bool {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := range min(len(x), len(y)) {
		m, _ := strconv.Atoi(x[i])
		n, _ := strconv.Atoi(y[i])
		if m != n {
			return m < n
		}
	}
	return false
}
