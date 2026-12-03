package mcpb

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	manifestVersion = "0.3"
	serverName      = "e2engine-mcp"
	archAMD64       = "amd64"
	archARM64       = "arm64"
	osDarwin        = "darwin"
	osLinux         = "linux"
	osWindows       = "windows"
	platformWindows = "win32"
	registryType    = "mcpb"
	transportStdio  = "stdio"
	displayName     = "E2Engine MCP"
	description     = "Model Context Protocol server for managing and running E2Engine tests."
	license         = "Apache-2.0"
	binaryType      = "binary"
	registryName    = "io.github.e2engine/e2engine-mcp"
	repositoryURL   = "https://github.com/e2engine/mcp"
	registrySchema  = "https://static.modelcontextprotocol.io/schemas/2025-12-11/server.schema.json"
)

var semanticVersion = regexp.MustCompile(
	`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)` +
		`(-[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?` +
		`(\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$`,
)

type Options struct {
	ArtifactsPath string
	OutputDir     string
	ServerJSON    string
	Version       string
	Tag           string
}

type goreleaserArtifact struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	GOOS   string `json:"goos"`
	GOARCH string `json:"goarch"`
	Type   string `json:"type"`
}

type goreleaserMetadata struct {
	Version string `json:"version"`
	Tag     string `json:"tag"`
}

type target struct {
	goos             string
	goarch           string
	platform         string
	filenamePlatform string
	binaryName       string
}

var targets = []target{
	{goos: osDarwin, goarch: archAMD64, platform: osDarwin, filenamePlatform: "osx-x64", binaryName: serverName},
	{goos: osDarwin, goarch: archARM64, platform: osDarwin, filenamePlatform: "osx-arm64", binaryName: serverName},
	{goos: osLinux, goarch: archAMD64, platform: osLinux, filenamePlatform: "linux-x64", binaryName: serverName},
	{goos: osLinux, goarch: archARM64, platform: osLinux, filenamePlatform: "linux-arm64", binaryName: serverName},
	{
		goos: osWindows, goarch: archAMD64, platform: platformWindows,
		filenamePlatform: "win-x64", binaryName: serverName + ".exe",
	},
	{
		goos: osWindows, goarch: archARM64, platform: platformWindows,
		filenamePlatform: "win-arm64", binaryName: serverName + ".exe",
	},
}

type manifest struct {
	ManifestVersion string         `json:"manifest_version"`
	Name            string         `json:"name"`
	DisplayName     string         `json:"display_name"`
	Version         string         `json:"version"`
	Description     string         `json:"description"`
	Author          author         `json:"author"`
	Repository      repository     `json:"repository"`
	Homepage        string         `json:"homepage"`
	Documentation   string         `json:"documentation"`
	Support         string         `json:"support"`
	ToolsGenerated  bool           `json:"tools_generated"`
	Keywords        []string       `json:"keywords"`
	License         string         `json:"license"`
	PrivacyPolicies []string       `json:"privacy_policies"`
	Compatibility   compatibility  `json:"compatibility"`
	Server          manifestServer `json:"server"`
}

type author struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type repository struct {
	Type   string `json:"type,omitempty"`
	URL    string `json:"url"`
	Source string `json:"source,omitempty"`
}

type compatibility struct {
	Platforms []string `json:"platforms"`
}

type manifestServer struct {
	Type       string    `json:"type"`
	EntryPoint string    `json:"entry_point"`
	MCPConfig  mcpConfig `json:"mcp_config"`
}

type mcpConfig struct {
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env"`
}

type registryDocument struct {
	Schema      string            `json:"$schema"`
	Name        string            `json:"name"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Version     string            `json:"version"`
	WebsiteURL  string            `json:"websiteUrl"`
	Repository  repository        `json:"repository"`
	License     string            `json:"license"`
	Packages    []registryPackage `json:"packages"`
}

type registryPackage struct {
	RegistryType string    `json:"registryType"`
	Identifier   string    `json:"identifier"`
	FileSHA256   string    `json:"fileSha256"`
	Transport    transport `json:"transport"`
}

type transport struct {
	Type string `json:"type"`
}

type bundle struct {
	path string
	hash string
}

func Package(options Options) error {
	version, tag, err := releaseIdentity(options)
	if err != nil {
		return err
	}
	version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	if !semanticVersion.MatchString(version) {
		return fmt.Errorf("invalid semantic version %q", version)
	}

	tag = strings.TrimSpace(tag)
	if tag == "" {
		tag = "v" + version
	}
	if strings.ContainsAny(tag, "/\\") || tag == "." || tag == ".." {
		return fmt.Errorf("invalid release tag %q", tag)
	}
	if options.ArtifactsPath == "" || options.OutputDir == "" || options.ServerJSON == "" {
		return errors.New("artifacts path, output directory, and server.json path are required")
	}

	artifacts, err := readArtifacts(options.ArtifactsPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(options.OutputDir, 0o755); err != nil {
		return fmt.Errorf("create MCPB output directory: %w", err)
	}

	bundles := make([]bundle, 0, len(targets))
	repositoryRoot := filepath.Dir(filepath.Dir(options.ArtifactsPath))
	for _, bundleTarget := range targets {
		binaryPath, err := findBinary(options.ArtifactsPath, artifacts, bundleTarget)
		if err != nil {
			return err
		}
		bundlePath := filepath.Join(options.OutputDir, serverName+"-"+bundleTarget.filenamePlatform+".mcpb")
		if bundleErr := writeBundle(bundlePath, binaryPath, repositoryRoot, version, bundleTarget); bundleErr != nil {
			return bundleErr
		}
		hash, err := fileSHA256(bundlePath)
		if err != nil {
			return err
		}
		bundles = append(bundles, bundle{path: bundlePath, hash: hash})
	}

	if err := writeServerJSON(options.ServerJSON, version, tag, bundles); err != nil {
		return err
	}
	return Validate(options.OutputDir, options.ServerJSON)
}

func releaseIdentity(options Options) (version, tag string, err error) {
	if strings.TrimSpace(options.Version) != "" {
		return options.Version, options.Tag, nil
	}
	metadataPath := filepath.Join(filepath.Dir(options.ArtifactsPath), "metadata.json")
	data, err := os.ReadFile(metadataPath)
	if err != nil {
		return "", "", fmt.Errorf("read GoReleaser metadata: %w", err)
	}
	var metadata goreleaserMetadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		return "", "", fmt.Errorf("decode GoReleaser metadata: %w", err)
	}
	return metadata.Version, metadata.Tag, nil
}

func Validate(bundleDir, serverJSONPath string) error {
	data, err := os.ReadFile(serverJSONPath)
	if err != nil {
		return fmt.Errorf("read server.json: %w", err)
	}
	var document registryDocument
	if err := json.Unmarshal(data, &document); err != nil {
		return fmt.Errorf("decode server.json: %w", err)
	}
	if document.Schema != registrySchema ||
		document.Name != registryName ||
		!semanticVersion.MatchString(document.Version) {
		return errors.New("server.json has invalid schema, name, or version")
	}
	if len(document.Packages) != len(targets) {
		return fmt.Errorf("server.json contains %d packages; want %d", len(document.Packages), len(targets))
	}

	seen := make(map[string]struct{}, len(document.Packages))
	expected := make(map[string]struct{}, len(targets))
	for _, target := range targets {
		expected[serverName+"-"+target.filenamePlatform+".mcpb"] = struct{}{}
	}
	for _, pkg := range document.Packages {
		if pkg.RegistryType != registryType || pkg.Transport.Type != transportStdio {
			return errors.New("server.json contains a non-MCPB or non-stdio package")
		}
		filename := filepath.Base(pkg.Identifier)
		if !strings.HasSuffix(filename, ".mcpb") || filename == ".mcpb" {
			return fmt.Errorf("invalid MCPB package URL %q", pkg.Identifier)
		}
		if _, ok := seen[filename]; ok {
			return fmt.Errorf("duplicate MCPB package %q", filename)
		}
		if _, ok := expected[filename]; !ok {
			return fmt.Errorf("unexpected MCPB package %q", filename)
		}
		seen[filename] = struct{}{}
		bundlePath := filepath.Join(bundleDir, filename)
		actualHash, err := fileSHA256(bundlePath)
		if err != nil {
			return err
		}
		if actualHash != pkg.FileSHA256 {
			return fmt.Errorf("MCPB hash mismatch for %q", filename)
		}
		if err := validateBundle(bundlePath, document.Version); err != nil {
			return err
		}
	}
	return nil
}

func readArtifacts(path string) ([]goreleaserArtifact, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read GoReleaser artifacts: %w", err)
	}
	var artifacts []goreleaserArtifact
	if err := json.Unmarshal(data, &artifacts); err != nil {
		return nil, fmt.Errorf("decode GoReleaser artifacts: %w", err)
	}
	return artifacts, nil
}

func findBinary(artifactsPath string, artifacts []goreleaserArtifact, want target) (string, error) {
	for _, artifact := range artifacts {
		if artifact.Type != "Binary" ||
			artifact.GOOS != want.goos ||
			artifact.GOARCH != want.goarch ||
			artifact.Name != want.binaryName {
			continue
		}
		path := artifact.Path
		if !filepath.IsAbs(path) {
			if _, err := os.Stat(path); err != nil {
				distDir := filepath.Dir(artifactsPath)
				path = filepath.Join(distDir, filepath.Base(filepath.Dir(path)), filepath.Base(path))
			}
		}
		info, err := os.Stat(path)
		if err != nil {
			return "", fmt.Errorf("stat %s/%s binary: %w", want.goos, want.goarch, err)
		}
		if !info.Mode().IsRegular() {
			return "", fmt.Errorf("%s/%s binary is not a regular file", want.goos, want.goarch)
		}
		return path, nil
	}
	return "", fmt.Errorf("GoReleaser binary not found for %s/%s", want.goos, want.goarch)
}

func writeBundle(bundlePath, binaryPath, repositoryRoot, version string, bundleTarget target) error {
	entryPoint := "server/" + bundleTarget.binaryName
	contents := manifest{
		ManifestVersion: manifestVersion,
		Name:            serverName,
		DisplayName:     displayName,
		Version:         version,
		Description:     description,
		Author:          author{Name: "E2Engine", URL: "https://github.com/e2engine"},
		Repository:      repository{Type: "git", URL: repositoryURL},
		Homepage:        repositoryURL,
		Documentation:   repositoryURL + "#readme",
		Support:         repositoryURL + "/issues",
		ToolsGenerated:  true,
		Keywords:        []string{"e2engine", "testing", "mcp"},
		License:         license,
		PrivacyPolicies: []string{repositoryURL + "/blob/main/PRIVACY.md"},
		Compatibility:   compatibility{Platforms: []string{bundleTarget.platform}},
		Server: manifestServer{
			Type:       binaryType,
			EntryPoint: entryPoint,
			MCPConfig: mcpConfig{
				Command: "${__dirname}/" + entryPoint,
				Args:    []string{},
				Env:     map[string]string{},
			},
		},
	}
	manifestData, err := json.MarshalIndent(contents, "", "  ")
	if err != nil {
		return fmt.Errorf("encode MCPB manifest: %w", err)
	}
	manifestData = append(manifestData, '\n')

	binary, err := os.Open(binaryPath)
	if err != nil {
		return fmt.Errorf("open MCP binary: %w", err)
	}
	defer binary.Close()

	return atomicWrite(bundlePath, 0o644, func(output io.Writer) error {
		archive := zip.NewWriter(output)
		if err := addBytes(archive, "manifest.json", manifestData, 0o644); err != nil {
			return err
		}
		if err := addFile(archive, entryPoint, binary, 0o755); err != nil {
			return err
		}
		for _, name := range []string{"LICENSE", "NOTICE"} {
			file, err := os.Open(filepath.Join(repositoryRoot, name))
			if err != nil {
				return fmt.Errorf("open %s: %w", name, err)
			}
			err = addFile(archive, name, file, 0o644)
			closeErr := file.Close()
			if err != nil {
				return err
			}
			if closeErr != nil {
				return fmt.Errorf("close %s: %w", name, closeErr)
			}
		}
		if err := archive.Close(); err != nil {
			return fmt.Errorf("close MCPB archive: %w", err)
		}
		return nil
	})
}

func writeServerJSON(path, version, tag string, bundles []bundle) error {
	sort.Slice(bundles, func(i, j int) bool {
		return filepath.Base(bundles[i].path) < filepath.Base(bundles[j].path)
	})
	document := registryDocument{
		Schema:      registrySchema,
		Name:        registryName,
		Title:       displayName,
		Description: description,
		Version:     version,
		WebsiteURL:  repositoryURL,
		Repository:  repository{URL: repositoryURL, Source: "github"},
		License:     license,
		Packages:    make([]registryPackage, 0, len(bundles)),
	}
	for _, item := range bundles {
		document.Packages = append(document.Packages, registryPackage{
			RegistryType: registryType,
			Identifier:   repositoryURL + "/releases/download/" + tag + "/" + filepath.Base(item.path),
			FileSHA256:   item.hash,
			Transport:    transport{Type: transportStdio},
		})
	}
	data, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return fmt.Errorf("encode server.json: %w", err)
	}
	data = append(data, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create server.json directory: %w", err)
	}
	return atomicWrite(path, 0o644, func(output io.Writer) error {
		_, err := output.Write(data)
		return err
	})
}

func validateBundle(path, version string) error {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return fmt.Errorf("open MCPB %q: %w", filepath.Base(path), err)
	}
	defer archive.Close()

	var decoded manifest
	var manifestFound, binaryFound bool
	for _, file := range archive.File {
		if file.Name != "manifest.json" {
			continue
		}
		reader, err := file.Open()
		if err != nil {
			return fmt.Errorf("open MCPB manifest: %w", err)
		}
		data, readErr := io.ReadAll(reader)
		closeErr := reader.Close()
		if readErr != nil {
			return fmt.Errorf("read MCPB manifest: %w", readErr)
		}
		if closeErr != nil {
			return fmt.Errorf("close MCPB manifest: %w", closeErr)
		}
		if err := json.Unmarshal(data, &decoded); err != nil {
			return fmt.Errorf("decode MCPB manifest: %w", err)
		}
		manifestFound = true
	}
	if !manifestFound {
		return fmt.Errorf("MCPB %q has no manifest.json", filepath.Base(path))
	}
	if decoded.ManifestVersion != manifestVersion || decoded.Name != serverName || decoded.Version != version {
		return fmt.Errorf("MCPB %q has invalid manifest identity", filepath.Base(path))
	}
	if decoded.Server.Type != binaryType ||
		decoded.Server.EntryPoint == "" ||
		decoded.Server.MCPConfig.Command != "${__dirname}/"+decoded.Server.EntryPoint {
		return fmt.Errorf("MCPB %q has invalid binary server configuration", filepath.Base(path))
	}
	for _, file := range archive.File {
		if file.Name == decoded.Server.EntryPoint && !file.FileInfo().IsDir() {
			binaryFound = true
			break
		}
	}
	if !binaryFound {
		return fmt.Errorf("MCPB %q is missing %q", filepath.Base(path), decoded.Server.EntryPoint)
	}
	return nil
}

func addBytes(archive *zip.Writer, name string, data []byte, mode os.FileMode) error {
	return addFile(archive, name, strings.NewReader(string(data)), mode)
}

func addFile(archive *zip.Writer, name string, reader io.Reader, mode os.FileMode) error {
	header := &zip.FileHeader{Name: name, Method: zip.Deflate}
	header.SetMode(mode)
	header.Modified = time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)
	entry, err := archive.CreateHeader(header)
	if err != nil {
		return fmt.Errorf("create MCPB entry %q: %w", name, err)
	}
	if _, err := io.Copy(entry, reader); err != nil {
		return fmt.Errorf("write MCPB entry %q: %w", name, err)
	}
	return nil
}

func fileSHA256(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open %q for hashing: %w", path, err)
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", fmt.Errorf("hash %q: %w", path, err)
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func atomicWrite(path string, mode os.FileMode, write func(io.Writer) error) error {
	temporary, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-*")
	if err != nil {
		return fmt.Errorf("create temporary file for %q: %w", path, err)
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if err := temporary.Chmod(mode); err != nil {
		temporary.Close()
		return fmt.Errorf("set permissions on temporary file for %q: %w", path, err)
	}
	if err := write(temporary); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return fmt.Errorf("sync temporary file for %q: %w", path, err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close temporary file for %q: %w", path, err)
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		return fmt.Errorf("replace %q: %w", path, err)
	}
	return nil
}
