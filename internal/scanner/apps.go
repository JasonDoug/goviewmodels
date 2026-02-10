package scanner

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/JasonDoug/goviewmodels/internal/model"
)

// AppDefinition describes how to find models for a specific AI application.
type AppDefinition struct {
	Name         model.SourceApp
	SearchPaths  func(homeDir string) []string
	FilePatterns []string
	// ManifestBased means we discover models through manifests (Ollama).
	ManifestBased bool
}

// KnownApps returns definitions for all supported AI applications.
func KnownApps() []AppDefinition {
	return []AppDefinition{
		{
			Name:          model.SourceOllama,
			SearchPaths:   ollamaPaths,
			ManifestBased: true,
		},
		{
			Name:         model.SourceLMStudio,
			SearchPaths:  lmStudioPaths,
			FilePatterns: []string{"*.gguf"},
		},
		{
			Name:         model.SourceGPT4All,
			SearchPaths:  gpt4allPaths,
			FilePatterns: []string{"*.gguf", "*.bin"},
		},
		{
			Name:         model.SourceJan,
			SearchPaths:  janPaths,
			FilePatterns: []string{"*.gguf"},
		},
		{
			Name:         model.SourceLocalAI,
			SearchPaths:  localAIPaths,
			FilePatterns: []string{"*.gguf", "*.safetensors"},
		},
		{
			Name:         model.SourceKoboldCPP,
			SearchPaths:  koboldPaths,
			FilePatterns: []string{"*.gguf"},
		},
		{
			Name:         model.SourceTextGenWebUI,
			SearchPaths:  textGenPaths,
			FilePatterns: []string{"*.gguf", "*.safetensors"},
		},
		{
			Name:         model.SourceLlamaCPP,
			SearchPaths:  llamaCPPPaths,
			FilePatterns: []string{"*.gguf"},
		},
	}
}

func ollamaPaths(home string) []string {
	paths := []string{filepath.Join(home, ".ollama", "models")}
	switch runtime.GOOS {
	case "darwin":
		paths = append(paths, filepath.Join(home, ".ollama", "models"))
	case "windows":
		if appdata := os.Getenv("LOCALAPPDATA"); appdata != "" {
			paths = append(paths, filepath.Join(appdata, "Ollama", "models"))
		}
	default:
		// Also check OLLAMA_MODELS env var.
		if envModels := os.Getenv("OLLAMA_MODELS"); envModels != "" {
			paths = append(paths, envModels)
		}
		// Check /usr/share/ollama for system installs.
		paths = append(paths, "/usr/share/ollama/.ollama/models")
	}
	return paths
}

func lmStudioPaths(home string) []string {
	switch runtime.GOOS {
	case "darwin":
		return []string{
			filepath.Join(home, ".cache", "lm-studio", "models"),
			filepath.Join(home, ".lmstudio", "models"),
		}
	case "windows":
		if appdata := os.Getenv("USERPROFILE"); appdata != "" {
			return []string{filepath.Join(appdata, ".cache", "lm-studio", "models")}
		}
		return nil
	default:
		return []string{
			filepath.Join(home, ".cache", "lm-studio", "models"),
			filepath.Join(home, ".lmstudio", "models"),
		}
	}
}

func gpt4allPaths(home string) []string {
	switch runtime.GOOS {
	case "darwin":
		return []string{filepath.Join(home, "Library", "Application Support", "nomic.ai", "GPT4All")}
	case "windows":
		if appdata := os.Getenv("LOCALAPPDATA"); appdata != "" {
			return []string{filepath.Join(appdata, "nomic.ai", "GPT4All")}
		}
		return nil
	default:
		return []string{filepath.Join(home, ".local", "share", "nomic.ai", "GPT4All")}
	}
}

func janPaths(home string) []string {
	return []string{
		filepath.Join(home, "jan", "models"),
		filepath.Join(home, ".jan", "models"),
	}
}

func localAIPaths(home string) []string {
	paths := []string{filepath.Join(home, ".local", "share", "localai", "models")}
	if runtime.GOOS == "linux" {
		paths = append(paths, "/usr/share/localai/models")
	}
	return paths
}

func koboldPaths(home string) []string {
	return []string{
		filepath.Join(home, "koboldcpp", "models"),
		filepath.Join(home, ".koboldcpp", "models"),
	}
}

func textGenPaths(home string) []string {
	return []string{
		filepath.Join(home, "text-generation-webui", "models"),
		filepath.Join(home, "oobabooga", "text-generation-webui", "models"),
	}
}

func llamaCPPPaths(home string) []string {
	return []string{
		filepath.Join(home, "llama.cpp", "models"),
		filepath.Join(home, ".cache", "llama.cpp"),
	}
}

// OllamaManifest represents the Ollama manifest JSON structure.
type OllamaManifest struct {
	SchemaVersion int           `json:"schemaVersion"`
	MediaType     string        `json:"mediaType"`
	Config        OllamaLayer   `json:"config"`
	Layers        []OllamaLayer `json:"layers"`
}

// OllamaLayer represents a layer in an Ollama manifest.
type OllamaLayer struct {
	MediaType string `json:"mediaType"`
	Digest    string `json:"digest"`
	Size      int64  `json:"size"`
}

// DiscoveredFile represents a raw found file before parsing.
type DiscoveredFile struct {
	Path      string
	Source    model.SourceApp
	ModelName string
}

// DiscoverOllamaModels discovers models by reading Ollama manifests.
func DiscoverOllamaModels(baseDir string) ([]DiscoveredFile, error) {
	manifestDir := filepath.Join(baseDir, "manifests")
	blobDir := filepath.Join(baseDir, "blobs")

	if _, err := os.Stat(manifestDir); os.IsNotExist(err) {
		return nil, nil
	}

	var discovered []DiscoveredFile

	err := filepath.Walk(manifestDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // skip errors
		}
		if info.IsDir() {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		var manifest OllamaManifest
		if err := json.Unmarshal(data, &manifest); err != nil {
			return nil
		}

		// Derive model name from manifest path.
		// Path pattern: manifests/registry.ollama.ai/library/{model}/{tag}
		relPath, _ := filepath.Rel(manifestDir, path)
		modelName := deriveOllamaName(relPath)

		for _, layer := range manifest.Layers {
			if layer.MediaType != "application/vnd.ollama.image.model" {
				continue
			}

			// Convert digest "sha256:abc123..." to blob path "sha256-abc123..."
			blobName := strings.Replace(layer.Digest, ":", "-", 1)
			blobPath := filepath.Join(blobDir, blobName)

			if _, err := os.Stat(blobPath); err == nil {
				discovered = append(discovered, DiscoveredFile{
					Path:      blobPath,
					Source:    model.SourceOllama,
					ModelName: modelName,
				})
			}
		}

		return nil
	})

	return discovered, err
}

// deriveOllamaName extracts a friendly model name from the manifest relative path.
// e.g., "registry.ollama.ai/library/llama3.2/latest" -> "llama3.2:latest"
func deriveOllamaName(relPath string) string {
	parts := strings.Split(filepath.ToSlash(relPath), "/")
	if len(parts) >= 2 {
		name := parts[len(parts)-2]
		tag := parts[len(parts)-1]
		return name + ":" + tag
	}
	return filepath.Base(relPath)
}
