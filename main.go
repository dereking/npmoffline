package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	NPMPackages    []string `yaml:"npm_packages"`
	NodeVersion   string   `yaml:"node_version"`
	NVM           NVMConfig `yaml:"nvm"`
	InstallTarget string   `yaml:"install_target"`
	Parallel      int      `yaml:"parallel"`
}

type NVMConfig struct {
	Version    string `yaml:"version"`
	InstallDir string `yaml:"install_dir"`
}

type PackageInfo struct {
	Name     string `json:"name"`
	Version  string `json:"version"`
	Newer    bool   `json:"newer"`
	Tarball  string `json:"tarball"`
}

func main() {
	fmt.Println("NPM Offline Environment Setup")
	fmt.Println("==============================")

	config, err := loadConfig("config.yaml")
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	osType := runtime.GOOS
	fmt.Printf("Detected OS: %s\n\n", strings.ToUpper(osType))

	// Install NVM
	if err := installNVM(config.NVM.InstallDir, config.NVM.Version, osType); err != nil {
		fmt.Printf("NVM installation failed: %v\n", err)
		os.Exit(1)
	}

	// Install Node
	if err := installNode(config.NVM.InstallDir, config.NodeVersion, osType); err != nil {
		fmt.Printf("Node installation failed: %v\n", err)
		os.Exit(1)
	}

	// Get npm global path
	npmGlobalPath, err := getNPMGlobalPath(config.NVM.InstallDir)
	if err != nil {
		fmt.Printf("Warning: Could not detect npm global path: %v\n", err)
		npmGlobalPath = detectFallbackGlobalPath()
	}
	fmt.Printf("NPM global path: %s\n\n", npmGlobalPath)

	// Analyze and install packages
	packages, err := analyzePackages(config.NPMPackages, config.NVM.InstallDir)
	if err != nil {
		fmt.Printf("Package analysis failed: %v\n", err)
		os.Exit(1)
	}

	if len(packages) == 0 {
		fmt.Println("All packages are up to date!")
	} else {
		if err := installNPMPackages(packages, config.InstallTarget, osType); err != nil {
			fmt.Printf("NPM packages installation failed: %v\n", err)
			os.Exit(1)
		}
	}

	fmt.Println("\nAll done!")
}

func loadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("parse yaml: %w", err)
	}

	// Expand $HOME in paths
	home, _ := os.UserHomeDir()
	config.NVM.InstallDir = expandPath(config.NVM.InstallDir, home)
	config.InstallTarget = expandPath(config.InstallTarget, home)

	// Set defaults
	if config.Parallel == 0 {
		config.Parallel = 3
	}
	if config.NodeVersion == "" {
		config.NodeVersion = "20"
	}
	if config.NVM.InstallDir == "" {
		config.NVM.InstallDir = filepath.Join(home, ".nvm")
	}
	if config.InstallTarget == "" {
		config.InstallTarget = filepath.Join(home, "npm-offline-packages")
	}

	return &config, nil
}

func getNPMGlobalPath(nvmDir string) (string, error) {
	// Source nvm and get npm global prefix
	nvmSh := filepath.Join(nvmDir, "nvm.sh")
	cmd := exec.Command("bash", "-c", fmt.Sprintf("source %s && nvm use default && npm config get prefix", nvmSh))
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = bytes.NewBufferString("")
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("nvm/npm: %w", err)
	}
	return strings.TrimSpace(out.String()), nil
}

func detectFallbackGlobalPath() string {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		return filepath.Join(home, "AppData", "Roaming", "npm")
	case "darwin", "linux":
		return filepath.Join(home, ".npm-global")
	}
	return filepath.Join(home, ".npm")
}

func analyzePackages(packages []string, nvmDir string) ([]PackageInfo, error) {
	nvmSh := filepath.Join(nvmDir, "nvm.sh")

	fmt.Println("Analyzing packages...")
	fmt.Println(strings.Repeat("-", 40))

	var toInstall []PackageInfo

	for _, pkg := range packages {
		info, err := getRemotePackageInfo(pkg)
		if err != nil {
			fmt.Printf("  %s: failed to fetch - %v\n", pkg, err)
			continue
		}

		// Check if installed and version
		installedVersion, isInstalled := getInstalledVersion(pkg, nvmSh)

		if isInstalled && installedVersion == info.Version {
			fmt.Printf("  %s @ %s (current)\n", pkg, info.Version)
		} else if isInstalled {
			fmt.Printf("  %s @ %s (installed: %s) - update available\n", pkg, info.Version, installedVersion)
			info.Newer = true
			toInstall = append(toInstall, info)
		} else {
			fmt.Printf("  %s @ %s (not installed)\n", pkg, info.Version)
			info.Newer = true
			toInstall = append(toInstall, info)
		}
	}

	fmt.Println("")
	return toInstall, nil
}

func getRemotePackageInfo(pkgName string) (PackageInfo, error) {
	cmd := exec.Command("npm", "view", pkgName, "--json")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return PackageInfo{}, fmt.Errorf("npm view: %s", stderr.String())
	}

	var pkgInfo struct {
		Version string `json:"version"`
		Dist    struct {
			Tarball string `json:"tarball"`
		} `json:"dist"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &pkgInfo); err != nil {
		return PackageInfo{}, fmt.Errorf("parse: %w", err)
	}

	return PackageInfo{
		Name:    pkgName,
		Version: pkgInfo.Version,
		Tarball: pkgInfo.Dist.Tarball,
	}, nil
}

func getInstalledVersion(pkgName string, nvmSh string) (string, bool) {
	cmd := exec.Command("bash", "-c", fmt.Sprintf("source %s && nvm use default && npm list -g %s --depth=0 --json 2>/dev/null | grep -o '\"version\":\"[^\"]*\"' | head -1", nvmSh, pkgName))
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = bytes.NewBufferString("")

	if err := cmd.Run(); err != nil {
		return "", false
	}

	output := out.String()
	if strings.Contains(output, "version") {
		start := strings.Index(output, "\"version\":\"") + 11
		end := strings.Index(output[start:], "\"") + start
		return output[start:end], true
	}
	return "", false
}

func installNVM(installDir, nvmVersion, osType string) error {
	fmt.Println("Installing NVM...")

	nvmSh := filepath.Join(installDir, "nvm.sh")
	if _, err := os.Stat(nvmSh); err == nil {
		fmt.Printf("   NVM already installed at %s\n", installDir)
		return nil
	}

	if err := os.MkdirAll(installDir, 0755); err != nil {
		return fmt.Errorf("create dir: %w", err)
	}

	nvmUrl := fmt.Sprintf("https://github.com/nvm-sh/nvm/archive/refs/tags/v%s.tar.gz", nvmVersion)
	archivePath := filepath.Join(installDir, fmt.Sprintf("nvm-%s.tar.gz", nvmVersion))

	if err := downloadFile(nvmUrl, archivePath); err != nil {
		return fmt.Errorf("download: %w", err)
	}

	tempDir := filepath.Join(installDir, "temp_nvm")
	os.MkdirAll(tempDir, 0755)

	if err := extractTarGz(archivePath, tempDir); err != nil {
		return fmt.Errorf("extract: %w", err)
	}

	srcDir := filepath.Join(tempDir, fmt.Sprintf("nvm-%s", nvmVersion))
	if err := moveDirContents(srcDir, installDir); err != nil {
		return fmt.Errorf("move: %w", err)
	}

	os.RemoveAll(tempDir)
	os.Remove(archivePath)

	fmt.Printf("   NVM installed to %s\n", installDir)
	return nil
}

func installNode(nvmDir, nodeVersion, osType string) error {
	fmt.Printf("Installing Node.js v%s...\n", nodeVersion)

	nvmSh := filepath.Join(nvmDir, "nvm.sh")
	if _, err := os.Stat(nvmSh); err != nil {
		return fmt.Errorf("NVM not found at %s", nvmSh)
	}

	// Check if the exact version is already installed
	cmd := exec.Command("bash", "-c", fmt.Sprintf("source %s && nvm list %s 2>/dev/null | grep -q 'v%s' && echo 'installed'", nvmSh, nodeVersion, nodeVersion))
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err == nil && strings.TrimSpace(out.String()) == "installed" {
		fmt.Printf("   Node.js v%s already installed\n", nodeVersion)
		return nil
	}

	// Install if not found
	cmd = exec.Command("bash", "-c", fmt.Sprintf("source %s && nvm install %s", nvmSh, nodeVersion))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("nvm install: %w", err)
	}

	// Set as default
	cmd = exec.Command("bash", "-c", fmt.Sprintf("source %s && nvm alias default %s", nvmSh, nodeVersion))
	cmd.Run()

	fmt.Printf("   Node.js v%s installed\n", nodeVersion)
	return nil
}

func installNPMPackages(packages []PackageInfo, installTarget string, osType string) error {
	fmt.Printf("Installing %d packages...\n", len(packages))
	fmt.Println(strings.Repeat("-", 40))

	home, _ := os.UserHomeDir()
	targetDir := expandPath(installTarget, home)
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return fmt.Errorf("create target dir: %w", err)
	}

	var installed []string

	for _, pkg := range packages {
		fmt.Printf("   Downloading %s@%s...\n", pkg.Name, pkg.Version)

		tarballName := fmt.Sprintf("%s-%s.tgz", pkg.Name, pkg.Version)
		tarballPath := filepath.Join(targetDir, tarballName)

		if err := downloadFile(pkg.Tarball, tarballPath); err != nil {
			fmt.Printf("      Failed: %v\n", err)
			continue
		}

		installed = append(installed, pkg.Name)
		fmt.Printf("      %s@%s done\n", pkg.Name, pkg.Version)
	}

	// Create manifest
	if err := createManifest(targetDir, packages); err != nil {
		return fmt.Errorf("create manifest: %w", err)
	}

	fmt.Printf("\n   Packages saved to %s\n", targetDir)
	return nil
}

func createManifest(dir string, packages []PackageInfo) error {
	manifestPath := filepath.Join(dir, "manifest.json")
	data, _ := json.MarshalIndent(map[string]interface{}{
		"version":  "1.0.0",
		"packages": packages,
	}, "", "  ")
	return os.WriteFile(manifestPath, data, 0644)
}

func downloadFile(url, destPath string) error {
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("http get: %w", err)
	}
	defer resp.Body.Close()

	out, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}

func extractTarGz(tarPath, destDir string) error {
	absTarPath, _ := filepath.Abs(tarPath)
	cmd := exec.Command("bash", "-c", fmt.Sprintf("gzip -dc '%s' | tar -xf - -C '%s'", absTarPath, destDir))
	return cmd.Run()
}

func moveDirContents(src, dest string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		relPath, _ := filepath.Rel(src, path)
		if relPath == "." {
			return nil
		}
		targetPath := filepath.Join(dest, relPath)

		if info.IsDir() {
			return os.MkdirAll(targetPath, info.Mode())
		}
		return os.Rename(path, targetPath)
	})
}

func expandPath(pathStr, home string) string {
	pathStr = strings.ReplaceAll(pathStr, "$HOME", home)
	pathStr = strings.ReplaceAll(pathStr, "~", home)
	return pathStr
}