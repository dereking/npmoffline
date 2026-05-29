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

type QmdModels struct {
	Embed   ModelConfig
	Rerank  ModelConfig
	Generate ModelConfig
	CacheDir string
}

type ModelConfig struct {
	Repo string
	File string
}

type Config struct {
	NPMPackages []string
	NodeVersion string
	NVMVersion  string
	InstallDir  string
	QmdModels   QmdModels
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

	pkgList, cfg, err := parseConfig(configFile)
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
	modelDir := filepath.Join(tmpDir, "models")
	os.MkdirAll(pkgDir, 0755)
	os.MkdirAll(nvmDir, 0755)
	os.MkdirAll(modelDir, 0755)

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

	// Download QMD models
	if cfg.QmdModels.Embed.Repo != "" {
		fmt.Printf("Downloading QMD models...\n")
		downloadModel(modelDir, cfg.QmdModels.Embed)
		downloadModel(modelDir, cfg.QmdModels.Rerank)
		downloadModel(modelDir, cfg.QmdModels.Generate)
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

	// Add QMD models
	models, _ := os.ReadDir(modelDir)
	for _, m := range models {
		if !m.IsDir() {
			addFile(tw, filepath.Join(modelDir, m.Name()), filepath.Join("models", m.Name()))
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

func parseConfig(configFile string) ([]PkgInfo, Config, error) {
	data, err := os.ReadFile(configFile)
	if err != nil {
		return nil, Config{}, err
	}

	content := string(data)
	var packages []PkgInfo
	var config Config

	// Defaults
	config.NVMVersion = "0.39.7"
	config.NodeVersion = "20"
	config.InstallDir = "$HOME/.nvm"

	inPackages := false
	inQmdModels := false

	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "npm_packages:") {
			inPackages = true
			inQmdModels = false
			continue
		}
		if strings.HasPrefix(line, "qmd_models:") {
			inPackages = false
			inQmdModels = true
			continue
		}
		if strings.HasPrefix(line, "node_version:") {
			inPackages = false
			inQmdModels = false
			if parts := strings.Split(line, ":"); len(parts) == 2 {
				config.NodeVersion = strings.Trim(strings.Trim(parts[1], "\"' "), "\"")
			}
			continue
		}
		if strings.HasPrefix(line, "nvm:") {
			inPackages = false
			inQmdModels = false
			continue
		}
		if strings.HasPrefix(line, "install_target:") {
			inPackages = false
			inQmdModels = false
			continue
		}

		// Parse qmd_models section
		if inQmdModels {
			// Detect which model section we're in
			if strings.HasPrefix(line, "embed:") || strings.HasPrefix(line, "- embed") {
				config.QmdModels.Embed = ModelConfig{}
			} else if strings.HasPrefix(line, "rerank:") || strings.HasPrefix(line, "- rerank") {
				config.QmdModels.Rerank = ModelConfig{}
			} else if strings.HasPrefix(line, "generate:") || strings.HasPrefix(line, "- generate") {
				config.QmdModels.Generate = ModelConfig{}
			}

			// Parse repo
			if strings.Contains(line, "repo:") {
				repo := extractQuoted(strings.SplitAfterN(line, "repo:", 2)[1])
				repo = strings.TrimSpace(repo)
				if config.QmdModels.Embed.Repo == "" {
					config.QmdModels.Embed.Repo = repo
				} else if config.QmdModels.Rerank.Repo == "" && config.QmdModels.Embed.Repo != "" {
					config.QmdModels.Rerank.Repo = repo
				} else if config.QmdModels.Generate.Repo == "" && config.QmdModels.Rerank.Repo != "" {
					config.QmdModels.Generate.Repo = repo
				}
			}
			// Parse file
			if strings.Contains(line, "file:") {
				file := extractQuoted(strings.SplitAfterN(line, "file:", 2)[1])
				file = strings.TrimSpace(file)
				if config.QmdModels.Embed.File == "" {
					config.QmdModels.Embed.File = file
				} else if config.QmdModels.Rerank.File == "" && config.QmdModels.Embed.File != "" {
					config.QmdModels.Rerank.File = file
				} else if config.QmdModels.Generate.File == "" && config.QmdModels.Rerank.File != "" {
					config.QmdModels.Generate.File = file
				}
			}
		}

		if strings.HasPrefix(line, "- ") && inPackages {
			pkgName := strings.TrimSpace(strings.TrimPrefix(line, "- "))
			pkgName = strings.Trim(pkgName, "\"' ")
			if pkgName != "" && !strings.HasPrefix(pkgName, "@tobilu/qmd") {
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

	return packages, config, nil
}

func extractQuoted(s string) string {
	s = strings.Trim(s, "\"' ")
	s = strings.Trim(s, "\"")
	s = strings.Trim(s, "'")
	return s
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

func downloadModel(modelDir string, model ModelConfig) {
	if model.Repo == "" || model.File == "" {
		return
	}
	url := fmt.Sprintf("https://huggingface.co/%s/resolve/main/%s", model.Repo, model.File)
	destPath := filepath.Join(modelDir, model.File)
	fmt.Printf("  %s\n", model.File)
	if err := downloadFile(url, destPath); err != nil {
		fmt.Printf("    Failed: %v\n", err)
	}
}