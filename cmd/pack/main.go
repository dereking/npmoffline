package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type PkgInfo struct {
	Name    string
	Version string
	Tarball string
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage:")
		fmt.Println("  pack --help                    Show help")
		fmt.Println("  pack --config <yaml>          Build installer for current platform")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "--help":
		fmt.Println("NPM Offline Pack Tool")
		fmt.Println("Builds offline installer for current platform")
		fmt.Println("")
		fmt.Println("Usage: pack --config <config.yaml>")
		fmt.Println("")
		fmt.Println("Outputs: npm-offline-<platform>.exe (Windows)")
		fmt.Println("         npm-offline-<platform>.sh (Linux/macOS)")

	case "--config":
		if len(os.Args) < 3 {
			fmt.Println("Usage: pack --config <config.yaml>")
			os.Exit(1)
		}
		buildInstaller(os.Args[2])

	default:
		fmt.Println("Unknown command:", os.Args[1])
		fmt.Println("Use: pack --help")
		os.Exit(1)
	}
}

func buildInstaller(configFile string) {
	platform := runtime.GOOS
	fmt.Printf("Building installer for %s...\n", platform)

	pkgList, err := parseConfig(configFile)
	if err != nil {
		fmt.Printf("Error reading config: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Building with %d packages...\n", len(pkgList))

	tmpDir, err := os.MkdirTemp("", "npm-offline")
	if err != nil {
		fmt.Printf("Error creating temp dir: %v\n", err)
		os.Exit(1)
	}
	defer os.RemoveAll(tmpDir)

	pkgDir := filepath.Join(tmpDir, "packages")
	nvmDir := filepath.Join(tmpDir, "nvm")
	os.MkdirAll(pkgDir, 0755)
	os.MkdirAll(nvmDir, 0755)

	// Download packages
	for _, pkg := range pkgList {
		tgzPath := filepath.Join(pkgDir, fmt.Sprintf("%s-%s.tgz", pkg.Name, pkg.Version))
		if err := downloadFile(pkg.Tarball, tgzPath); err != nil {
			fmt.Printf("  Failed: %s - %v\n", pkg.Name, err)
			continue
		}
		fmt.Printf("  %s@%s\n", pkg.Name, pkg.Version)
	}

	// Download NVM
	fmt.Printf("Downloading NVM...\n")
	nvmUrl := "https://github.com/nvm-sh/nvm/archive/refs/tags/v0.39.7.tar.gz"
	nvmTar := filepath.Join(nvmDir, "nvm.tar.gz")
	if err := downloadFile(nvmUrl, nvmTar); err != nil {
		fmt.Printf("  Failed NVM: %v\n", err)
	}

	// Create tarball
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)

	addFile(tw, configFile, "config.yaml")

	var installScript string
	switch platform {
	case "windows":
		installScript = "install-windows.ps1"
	case "linux":
		installScript = "install-linux.sh"
	case "darwin":
		installScript = "install-macos.sh"
	default:
		installScript = "install.sh"
	}

	scriptPath := installScript
	if _, err := os.Stat(scriptPath); err == nil {
		addFile(tw, scriptPath, installScript)
	}

	if _, err := os.Stat(nvmTar); err == nil {
		addFile(tw, nvmTar, "nvm.tar.gz")
	}

	pkgs, _ := os.ReadDir(pkgDir)
	for _, pkg := range pkgs {
		if !pkg.IsDir() && strings.HasSuffix(pkg.Name(), ".tgz") {
			addFile(tw, filepath.Join(pkgDir, pkg.Name()), filepath.Join("packages", pkg.Name()))
		}
	}

	tw.Close()

	// Create output file
	var output string
	switch platform {
	case "windows":
		output = "npm-offline-windows.exe"
	case "linux":
		output = "npm-offline-linux.sh"
	case "darwin":
		output = "npm-offline-macos.sh"
	default:
		output = "npm-offline.sh"
	}

	out, err := os.Create(output)
	if err != nil {
		fmt.Printf("Error creating output: %v\n", err)
		os.Exit(1)
	}
	defer out.Close()

	// Write extractor script
	switch platform {
	case "windows":
		writeWindowsExtractor(out)
	case "linux", "darwin":
		writeUnixExtractor(out, installScript)
	}

	// Write tarball
	gz := gzip.NewWriter(out)
	gz.Write(buf.Bytes())
	gz.Close()
	out.Chmod(0755)

	fmt.Printf("Created: %s (%d bytes)\n", output, buf.Len())
}

func writeUnixExtractor(out *os.File, installScript string) {
	fmt.Fprintln(out, "#!/bin/bash")
	fmt.Fprintln(out, "set -e")
	fmt.Fprintln(out, "SCRIPT_DIR=$(cd $(dirname $0) && pwd)")
	fmt.Fprintln(out, "echo 'NPM Offline Environment Installer'")
	fmt.Fprintln(out, "echo '================================='")
	fmt.Fprintln(out, "mkdir -p /tmp/npm-offline")
	fmt.Fprintln(out, "tail -n +10 $SCRIPT_DIR/$0 | gzip -dc | tar -xf - -C /tmp/npm-offline")
	fmt.Fprintf(out, "chmod +x /tmp/npm-offline/%s\n", installScript)
	fmt.Fprintf(out, "/tmp/npm-offline/%s \"$@\"\n", installScript)
}

func writeWindowsExtractor(out *os.File) {
	fmt.Fprint(out, `@echo off
setlocal EnableDelayedExpansion
set "SCRIPT_DIR=%~dp0"
set "TEMP_DIR=%TEMP%\npm-offline-!RANDOM!"
if exist "!TEMP_DIR!" goto :skip
mkdir "!TEMP_DIR!" 2>nul
for /f "tokens=2* skip=9" %%a in ('findstr /n "^" "%~f0"') do (
    findstr /v "^" "!TEMP_DIR!\data.tar.gz" >nul 2>&1 || echo.%%a >> "!TEMP_DIR!\data.tar.gz"
)
powershell -Command "Expand-Archive -Path '!TEMP_DIR!\data.tar.gz' -DestinationPath '!TEMP_DIR!' -Force"
:skip
powershell -ExecutionPolicy Bypass -File "!TEMP_DIR!\install-windows.ps1" %*
exit /b 0
::ARCHIVE
`)
}

func parseConfig(configFile string) ([]PkgInfo, error) {
	data, err := os.ReadFile(configFile)
	if err != nil {
		return nil, err
	}

	content := string(data)
	var packages []PkgInfo

	inPackages := false
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "npm_packages:") {
			inPackages = true
			continue
		}
		if strings.HasPrefix(line, "node_version:") ||
			strings.HasPrefix(line, "nvm:") ||
			strings.HasPrefix(line, "install_target:") {
			inPackages = false
			continue
		}
		if strings.HasPrefix(line, "- ") && inPackages {
			pkgName := strings.TrimSpace(strings.TrimPrefix(line, "- "))
			pkgName = strings.Trim(pkgName, "\"' ")
			if pkgName != "" {
				ver := getLatestVersion(pkgName)
				tarball := fmt.Sprintf("https://registry.npmjs.org/%s/-/%s-%s.tgz", pkgName, pkgName, ver)
				packages = append(packages, PkgInfo{
					Name:    pkgName,
					Version: ver,
					Tarball: tarball,
				})
			}
		}
	}

	return packages, nil
}

func getLatestVersion(pkgName string) string {
	cmd := exec.Command("npm", "view", pkgName, "version")
	out, _ := cmd.Output()
	return strings.TrimSpace(string(out))
}

func downloadFile(url, destPath string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	out, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}

func addFile(tw *tar.Writer, path, name string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}

	hdr := &tar.Header{
		Name: name,
		Mode: 0644,
		Size: int64(len(data)),
	}
	tw.WriteHeader(hdr)
	tw.Write(data)
}