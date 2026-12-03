package mcpb

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPackage(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"LICENSE", "NOTICE"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(name+" contents\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	artifacts := make([]goreleaserArtifact, 0, len(targets))
	for _, target := range targets {
		binaryPath := filepath.Join(root, "dist", target.goos+"_"+target.goarch, target.binaryName)
		if err := os.MkdirAll(filepath.Dir(binaryPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(binaryPath, []byte(target.goos+"/"+target.goarch), 0o755); err != nil {
			t.Fatal(err)
		}
		artifacts = append(artifacts, goreleaserArtifact{
			Name:   target.binaryName,
			Path:   binaryPath,
			GOOS:   target.goos,
			GOARCH: target.goarch,
			Type:   "Binary",
		})
	}
	artifactsData, err := json.Marshal(artifacts)
	if err != nil {
		t.Fatal(err)
	}
	artifactsPath := filepath.Join(root, "dist", "artifacts.json")
	if err := os.WriteFile(artifactsPath, artifactsData, 0o644); err != nil {
		t.Fatal(err)
	}

	outputDir := filepath.Join(root, "release", "mcpb")
	serverJSONPath := filepath.Join(root, "release", "server.json")
	if err := Package(Options{
		ArtifactsPath: artifactsPath,
		OutputDir:     outputDir,
		ServerJSON:    serverJSONPath,
		Version:       "v0.3.0",
		Tag:           "v0.3.0",
	}); err != nil {
		t.Fatalf("Package() error = %v", err)
	}

	if err := Validate(outputDir, serverJSONPath); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	serverJSONData, err := os.ReadFile(serverJSONPath)
	if err != nil {
		t.Fatal(err)
	}
	var document registryDocument
	if err := json.Unmarshal(serverJSONData, &document); err != nil {
		t.Fatal(err)
	}
	if document.Version != "0.3.0" || len(document.Packages) != len(targets) {
		t.Fatalf("unexpected server.json: version = %q, packages = %d", document.Version, len(document.Packages))
	}
	for _, pkg := range document.Packages {
		if !strings.Contains(pkg.Identifier, "/releases/download/v0.3.0/") {
			t.Errorf("package URL = %q", pkg.Identifier)
		}
		if len(pkg.FileSHA256) != 64 {
			t.Errorf("hash length = %d", len(pkg.FileSHA256))
		}
	}

	windowsBundle, err := zip.OpenReader(filepath.Join(outputDir, serverName+"-win-arm64.mcpb"))
	if err != nil {
		t.Fatal(err)
	}
	defer windowsBundle.Close()
	var gotManifest manifest
	for _, file := range windowsBundle.File {
		if file.Name != "manifest.json" {
			continue
		}
		reader, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		if err := json.NewDecoder(reader).Decode(&gotManifest); err != nil {
			reader.Close()
			t.Fatal(err)
		}
		if err := reader.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if gotManifest.Compatibility.Platforms[0] != "win32" {
		t.Errorf("platform = %q", gotManifest.Compatibility.Platforms[0])
	}
	if gotManifest.Server.EntryPoint != "server/e2engine-mcp.exe" {
		t.Errorf("entry point = %q", gotManifest.Server.EntryPoint)
	}
}

func TestPackageRejectsInvalidVersion(t *testing.T) {
	err := Package(Options{
		ArtifactsPath: "dist/artifacts.json",
		OutputDir:     "release/mcpb",
		ServerJSON:    "release/server.json",
		Version:       "development",
	})
	if err == nil || !strings.Contains(err.Error(), "invalid semantic version") {
		t.Fatalf("Package() error = %v", err)
	}
}

func TestValidateDetectsHashMismatch(t *testing.T) {
	root := t.TempDir()
	bundlePath := filepath.Join(root, "e2engine-mcp-linux-x64.mcpb")
	if err := os.WriteFile(bundlePath, []byte("changed"), 0o644); err != nil {
		t.Fatal(err)
	}
	document := registryDocument{
		Schema:   registrySchema,
		Name:     registryName,
		Version:  "0.3.0",
		Packages: make([]registryPackage, len(targets)),
	}
	for i := range document.Packages {
		document.Packages[i] = registryPackage{
			RegistryType: "mcpb",
			Identifier:   repositoryURL + "/releases/download/v0.3.0/e2engine-mcp-linux-x64.mcpb",
			FileSHA256:   strings.Repeat("0", 64),
			Transport:    transport{Type: "stdio"},
		}
	}
	data, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	serverJSONPath := filepath.Join(root, "server.json")
	if err := os.WriteFile(serverJSONPath, data, 0o644); err != nil {
		t.Fatal(err)
	}

	err = Validate(root, serverJSONPath)
	if err == nil || !strings.Contains(err.Error(), "hash mismatch") {
		t.Fatalf("Validate() error = %v", err)
	}
}
