//go:build ignore

// sync_icons.go downloads pinned upstream Lucide SVG icons and license into
// yui/icons/, and derives solid filled variants where needed.
//
// Usage:
//
//	go run scripts/sync_icons.go
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const defaultLucideTag = "1.89.0"

var upstreamIcons = []string{
	"plus",
	"x",
	"play",
	"star",
	"circle-exclamation-point",
	"check",
	"copy",
	"trash",
	"panel-top",
	"chevron-left",
	"chevron-right",
	"chevron-down",
	"calendar",
	"clock",
	"search",
	"send",
	"save",
	"download",
	"pencil",
	"circle-check",
	"info",
	"panel-left",
	"panel-left-close",
	"panel-left-open",
	"panel-right",
	"menu",
	"layout-grid",
	"sliders-horizontal",
	"layers",
	"terminal",
	"settings",
	"folder",
	"folder-open",
	"file",
	"tag",
	"minus",
	"chevron-up",
	"eye",
	"eye-off",
}

func main() {
	tag := flag.String("tag", defaultLucideTag, "upstream lucide-icons/lucide git tag")
	outDir := flag.String("out", filepath.Join("yui", "icons"), "output directory for SVG files and LICENSE")
	flag.Parse()

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fatalf("create output dir %s: %v", *outDir, err)
	}

	client := &http.Client{Timeout: 20 * time.Second}
	baseURL := fmt.Sprintf("https://raw.githubusercontent.com/lucide-icons/lucide/%s", *tag)

	// 1. Download upstream ISC LICENSE.
	licenseBytes, err := fetch(client, baseURL+"/LICENSE")
	if err != nil {
		fatalf("fetch LICENSE: %v", err)
	}
	if err := os.WriteFile(filepath.Join(*outDir, "LICENSE"), licenseBytes, 0o644); err != nil {
		fatalf("write LICENSE: %v", err)
	}
	fmt.Printf("wrote %s\n", filepath.Join(*outDir, "LICENSE"))

	// 2. Download upstream SVGs.
	var starSVG []byte
	for _, name := range upstreamIcons {
		url := fmt.Sprintf("%s/icons/%s.svg", baseURL, name)
		data, err := fetch(client, url)
		if err != nil {
			fatalf("fetch %s: %v", name, err)
		}
		if !bytes.Contains(data, []byte("<svg")) {
			fatalf("unexpected SVG content for %s", name)
		}
		dst := filepath.Join(*outDir, name+".svg")
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			fatalf("write %s: %v", dst, err)
		}
		fmt.Printf("wrote %s\n", dst)
		if name == "star" {
			starSVG = data
		}
	}

	// 3. Derive star-filled.svg from upstream star.svg.
	const (
		fillNone    = `fill="none"`
		fillCurrent = `fill="currentColor"`
	)
	if !bytes.Contains(starSVG, []byte(fillNone)) {
		fatalf("star.svg does not contain %s; cannot derive star-filled.svg", fillNone)
	}
	starFilled := strings.Replace(string(starSVG), fillNone, fillCurrent, 1)
	filledPath := filepath.Join(*outDir, "star-filled.svg")
	if err := os.WriteFile(filledPath, []byte(starFilled), 0o644); err != nil {
		fatalf("write %s: %v", filledPath, err)
	}
	fmt.Printf("wrote %s (derived from star.svg)\n", filledPath)
}

func fetch(client *http.Client, url string) ([]byte, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: status %s", url, resp.Status)
	}
	return body, nil
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "sync_icons: "+format+"\n", args...)
	os.Exit(1)
}
