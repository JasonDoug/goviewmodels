package scanner

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/JasonDoug/goviewmodels/internal/model"
)

// ScanOptions configures the scanner.
type ScanOptions struct {
	ExtraPaths   []string
	SkipApps     []model.SourceApp
	Concurrency  int
	ProgressFunc func(scanned, total int, current string)
}

// ScanResult holds the complete scan output.
type ScanResult struct {
	Models    []model.ModelInfo
	Errors    []ScanError
	Duration  time.Duration
	AppsFound map[model.SourceApp]int
}

// ScanError represents a non-fatal scan error.
type ScanError struct {
	Path   string
	Source model.SourceApp
	Err    error
}

// Scanner performs model discovery and parsing.
type Scanner struct {
	homeDir string
	opts    ScanOptions
}

// New creates a Scanner.
func New(opts ScanOptions) *Scanner {
	if opts.Concurrency <= 0 {
		opts.Concurrency = runtime.NumCPU()
	}
	homeDir, _ := os.UserHomeDir()
	return &Scanner{homeDir: homeDir, opts: opts}
}

// Scan performs the full discovery and parsing pipeline.
func (s *Scanner) Scan() (*ScanResult, error) {
	start := time.Now()

	skipSet := make(map[model.SourceApp]bool)
	for _, app := range s.opts.SkipApps {
		skipSet[app] = true
	}

	// Phase 1: Discover files.
	var allFiles []DiscoveredFile

	for _, app := range KnownApps() {
		if skipSet[app.Name] {
			continue
		}

		paths := app.SearchPaths(s.homeDir)

		if app.ManifestBased {
			for _, p := range paths {
				if _, err := os.Stat(p); os.IsNotExist(err) {
					continue
				}
				files, err := DiscoverOllamaModels(p)
				if err != nil {
					continue
				}
				allFiles = append(allFiles, files...)
			}
			continue
		}

		for _, searchPath := range paths {
			if _, err := os.Stat(searchPath); os.IsNotExist(err) {
				continue
			}
			files := discoverFiles(searchPath, app.Name, app.FilePatterns)
			allFiles = append(allFiles, files...)
		}
	}

	// Scan extra paths.
	for _, extraPath := range s.opts.ExtraPaths {
		if _, err := os.Stat(extraPath); os.IsNotExist(err) {
			continue
		}
		files := discoverFiles(extraPath, model.SourceCustom, []string{"*.gguf", "*.safetensors"})
		allFiles = append(allFiles, files...)
	}

	// Phase 2: Deduplicate by inode.
	allFiles = deduplicateByInode(allFiles)

	total := len(allFiles)

	// Phase 3: Parse concurrently.
	type parseResult struct {
		model model.ModelInfo
		err   *ScanError
	}

	results := make(chan parseResult, total)
	var wg sync.WaitGroup

	// Worker pool.
	work := make(chan int, total)
	for i := 0; i < s.opts.Concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range work {
				df := allFiles[idx]
				mi, err := parseModelFile(df)
				if err != nil {
					results <- parseResult{err: &ScanError{Path: df.Path, Source: df.Source, Err: err}}
				} else {
					results <- parseResult{model: *mi}
				}
			}
		}()
	}

	// Feed work and track progress.
	go func() {
		for i := range allFiles {
			work <- i
		}
		close(work)
		wg.Wait()
		close(results)
	}()

	// Collect results.
	var models []model.ModelInfo
	var scanErrors []ScanError
	scanned := 0

	for res := range results {
		scanned++
		if res.err != nil {
			scanErrors = append(scanErrors, *res.err)
		} else {
			models = append(models, res.model)
		}
		if s.opts.ProgressFunc != nil {
			current := ""
			if res.err != nil {
				current = res.err.Path
			} else {
				current = res.model.Name
			}
			s.opts.ProgressFunc(scanned, total, current)
		}
	}

	// Build app counts.
	appsFound := make(map[model.SourceApp]int)
	for _, m := range models {
		appsFound[m.Source]++
	}

	return &ScanResult{
		Models:    models,
		Errors:    scanErrors,
		Duration:  time.Since(start),
		AppsFound: appsFound,
	}, nil
}

func discoverFiles(root string, source model.SourceApp, patterns []string) []DiscoveredFile {
	var files []DiscoveredFile

	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			return nil
		}

		name := strings.ToLower(info.Name())
		for _, pattern := range patterns {
			matched, _ := filepath.Match(pattern, name)
			if matched {
				modelName := deriveModelName(root, path, source)
				files = append(files, DiscoveredFile{
					Path:      path,
					Source:    source,
					ModelName: modelName,
				})
				break
			}
		}

		return nil
	})

	return files
}

func deriveModelName(root, filePath string, source model.SourceApp) string {
	rel, err := filepath.Rel(root, filePath)
	if err != nil {
		return filepath.Base(filePath)
	}

	// For LM Studio: paths like "publisher/model-name/file.gguf"
	// Use publisher/model-name as the model name.
	parts := strings.Split(filepath.ToSlash(rel), "/")
	if len(parts) >= 3 && source == model.SourceLMStudio {
		return parts[0] + "/" + parts[1]
	}

	// For most apps: use the filename without extension.
	base := filepath.Base(filePath)
	ext := filepath.Ext(base)
	return strings.TrimSuffix(base, ext)
}

func deduplicateByInode(files []DiscoveredFile) []DiscoveredFile {
	type devIno struct {
		dev uint64
		ino uint64
	}

	seen := make(map[devIno]bool)
	var unique []DiscoveredFile

	for _, f := range files {
		info, err := os.Stat(f.Path)
		if err != nil {
			continue
		}
		stat, ok := info.Sys().(*syscall.Stat_t)
		if !ok {
			// Can't get inode, keep the file.
			unique = append(unique, f)
			continue
		}

		key := devIno{dev: stat.Dev, ino: stat.Ino}
		if seen[key] {
			continue
		}
		seen[key] = true
		unique = append(unique, f)
	}

	return unique
}

func parseModelFile(df DiscoveredFile) (*model.ModelInfo, error) {
	info, err := os.Stat(df.Path)
	if err != nil {
		return nil, fmt.Errorf("stat: %w", err)
	}

	mi := &model.ModelInfo{
		ID:           fileID(df.Path),
		FileName:     filepath.Base(df.Path),
		FilePath:     df.Path,
		Source:       df.Source,
		FileSize:     info.Size(),
		LinkStatus:   model.LinkNone,
		DiscoveredAt: time.Now(),
		ModifiedAt:   info.ModTime(),
	}

	// Detect format.
	ext := strings.ToLower(filepath.Ext(df.Path))
	switch ext {
	case ".gguf":
		mi.Format = model.FormatGGUF
	case ".safetensors":
		mi.Format = model.FormatSafeTensors
	default:
		// Extensionless (Ollama blobs) - check magic.
		if IsGGUF(df.Path) {
			mi.Format = model.FormatGGUF
		} else {
			mi.Format = model.FormatUnknown
		}
	}

	// Parse metadata.
	switch mi.Format {
	case model.FormatGGUF:
		meta, err := ParseGGUF(df.Path)
		if err != nil {
			// Partial parse is still useful.
			if meta != nil {
				mi.GGUF = meta
			}
		} else {
			mi.GGUF = meta
		}

		if mi.GGUF != nil {
			if mi.GGUF.Name != "" {
				mi.Name = mi.GGUF.Name
			}
			mi.QuantLabel = mi.GGUF.FileType.String()
			mi.ContextLength = mi.GGUF.ContextLength
			params := EstimateParamCount(mi.FileSize, mi.GGUF.FileType)
			mi.ParamCount = FormatParamCount(params)
		}

	case model.FormatSafeTensors:
		meta, err := ParseSafeTensors(df.Path)
		if err == nil {
			mi.SafeTensors = meta
			mi.ParamCount = FormatParamCount(meta.TotalElements)
		}
		mi.QuantLabel = "FP16" // most safetensors are FP16
		if meta != nil && len(meta.Dtypes) > 0 {
			mi.QuantLabel = strings.Join(meta.Dtypes, "/")
		}
	}

	// Use discovered model name if no metadata name.
	if mi.Name == "" {
		if df.ModelName != "" {
			mi.Name = df.ModelName
		} else {
			mi.Name = strings.TrimSuffix(mi.FileName, filepath.Ext(mi.FileName))
		}
	}

	// Estimate VRAM.
	mi.VRAMEstimate = EstimateVRAM(mi)

	return mi, nil
}

func fileID(path string) string {
	h := sha256.Sum256([]byte(path))
	return fmt.Sprintf("%x", h[:8])
}
