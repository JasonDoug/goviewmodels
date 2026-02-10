package repository

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/JasonDoug/goviewmodels/internal/config"
	"github.com/JasonDoug/goviewmodels/internal/model"
)

// Manifest tracks all linked models.
type Manifest struct {
	Version   int                      `json:"version"`
	UpdatedAt time.Time                `json:"updated_at"`
	Models    map[string]ManifestEntry `json:"models"`
}

// ManifestEntry tracks a single linked model.
type ManifestEntry struct {
	ID           string           `json:"id"`
	Name         string           `json:"name"`
	OriginalPath string           `json:"original_path"`
	LinkedPath   string           `json:"linked_path"`
	LinkType     model.LinkStatus `json:"link_type"`
	FileSize     int64            `json:"file_size"`
	Source       model.SourceApp  `json:"source"`
	LinkedAt     time.Time        `json:"linked_at"`
}

// Repository manages the centralized model directory.
type Repository struct {
	cfg      *config.Config
	manifest *Manifest
}

// New creates or opens the repository.
func New(cfg *config.Config) (*Repository, error) {
	if err := os.MkdirAll(cfg.LibraryDir(), 0755); err != nil {
		return nil, fmt.Errorf("create library dir: %w", err)
	}

	r := &Repository{
		cfg: cfg,
		manifest: &Manifest{
			Version: 1,
			Models:  make(map[string]ManifestEntry),
		},
	}

	// Load existing manifest if present.
	_ = r.LoadManifest()

	return r, nil
}

// Link creates a hardlink (or symlink fallback) for a model.
func (r *Repository) Link(info *model.ModelInfo) error {
	targetDir := filepath.Join(
		r.cfg.LibraryDir(),
		string(info.Source),
		sanitizeName(info.Name),
	)
	targetPath := filepath.Join(targetDir, info.FileName)

	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return fmt.Errorf("mkdir %s: %w", targetDir, err)
	}

	// Check if already linked to same inode.
	if sameInode(info.FilePath, targetPath) {
		return r.updateManifest(info, targetPath, model.LinkHard)
	}

	// Remove existing file at target if different.
	if _, err := os.Lstat(targetPath); err == nil {
		os.Remove(targetPath)
	}

	// Try hardlink first.
	err := os.Link(info.FilePath, targetPath)
	if err == nil {
		return r.updateManifest(info, targetPath, model.LinkHard)
	}

	// Check cross-device error for symlink fallback.
	if isCrossDeviceError(err) {
		if err := os.Symlink(info.FilePath, targetPath); err != nil {
			return fmt.Errorf("symlink fallback: %w", err)
		}
		return r.updateManifest(info, targetPath, model.LinkSymbolic)
	}

	return fmt.Errorf("link: %w", err)
}

// Unlink removes a linked model from the repository.
func (r *Repository) Unlink(id string) error {
	entry, ok := r.manifest.Models[id]
	if !ok {
		return fmt.Errorf("model %s not in manifest", id)
	}

	if err := os.Remove(entry.LinkedPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove: %w", err)
	}

	// Clean up empty parent directories.
	dir := filepath.Dir(entry.LinkedPath)
	for dir != r.cfg.LibraryDir() {
		entries, _ := os.ReadDir(dir)
		if len(entries) > 0 {
			break
		}
		os.Remove(dir)
		dir = filepath.Dir(dir)
	}

	delete(r.manifest.Models, id)
	return r.SaveManifest()
}

// Sync reconciles the manifest with actual filesystem state.
func (r *Repository) Sync(models []model.ModelInfo) error {
	// Remove manifest entries where the original file no longer exists.
	for id, entry := range r.manifest.Models {
		if _, err := os.Stat(entry.OriginalPath); os.IsNotExist(err) {
			// Original gone - remove link and manifest entry.
			os.Remove(entry.LinkedPath)
			delete(r.manifest.Models, id)
		} else if _, err := os.Stat(entry.LinkedPath); os.IsNotExist(err) {
			// Link gone - remove manifest entry.
			delete(r.manifest.Models, id)
		}
	}

	return r.SaveManifest()
}

// GetLinkStatus checks if a model is already linked.
func (r *Repository) GetLinkStatus(info *model.ModelInfo) model.LinkStatus {
	entry, ok := r.manifest.Models[info.ID]
	if !ok {
		return model.LinkNone
	}
	// Verify the link still exists.
	if _, err := os.Lstat(entry.LinkedPath); os.IsNotExist(err) {
		return model.LinkNone
	}
	return entry.LinkType
}

// AnnotateModels adds link status info to a slice of ModelInfo.
func (r *Repository) AnnotateModels(models []model.ModelInfo) []model.ModelInfo {
	for i := range models {
		models[i].LinkStatus = r.GetLinkStatus(&models[i])
		if entry, ok := r.manifest.Models[models[i].ID]; ok {
			models[i].LinkedPath = entry.LinkedPath
		}
	}
	return models
}

// LoadManifest reads the manifest from disk.
func (r *Repository) LoadManifest() error {
	data, err := os.ReadFile(r.cfg.ManifestPath())
	if err != nil {
		return err
	}
	return json.Unmarshal(data, r.manifest)
}

// SaveManifest writes the manifest to disk.
func (r *Repository) SaveManifest() error {
	r.manifest.UpdatedAt = time.Now()

	data, err := json.MarshalIndent(r.manifest, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(r.cfg.ManifestPath(), data, 0644)
}

func (r *Repository) updateManifest(info *model.ModelInfo, linkedPath string, linkType model.LinkStatus) error {
	r.manifest.Models[info.ID] = ManifestEntry{
		ID:           info.ID,
		Name:         info.Name,
		OriginalPath: info.FilePath,
		LinkedPath:   linkedPath,
		LinkType:     linkType,
		FileSize:     info.FileSize,
		Source:       info.Source,
		LinkedAt:     time.Now(),
	}

	info.LinkStatus = linkType
	info.LinkedPath = linkedPath

	return r.SaveManifest()
}

var unsafeChars = regexp.MustCompile(`[^a-zA-Z0-9._-]`)

func sanitizeName(name string) string {
	name = strings.ReplaceAll(name, "/", "_")
	name = strings.ReplaceAll(name, ":", "_")
	name = unsafeChars.ReplaceAllString(name, "_")
	if len(name) > 200 {
		name = name[:200]
	}
	return name
}

func sameInode(path1, path2 string) bool {
	stat1, err1 := os.Stat(path1)
	stat2, err2 := os.Stat(path2)
	if err1 != nil || err2 != nil {
		return false
	}
	sys1, ok1 := stat1.Sys().(*syscall.Stat_t)
	sys2, ok2 := stat2.Sys().(*syscall.Stat_t)
	if !ok1 || !ok2 {
		return false
	}
	return sys1.Dev == sys2.Dev && sys1.Ino == sys2.Ino
}

func isCrossDeviceError(err error) bool {
	var linkErr *os.LinkError
	if errors.As(err, &linkErr) {
		return errors.Is(linkErr.Err, syscall.EXDEV)
	}
	return false
}
