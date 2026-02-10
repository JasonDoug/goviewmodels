package scanner

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/JasonDoug/goviewmodels/internal/model"
)

const (
	ggufMagic     uint32 = 0x46554747 // "GGUF" as little-endian uint32
	maxArrayLen          = 10_000_000  // cap array reads to prevent OOM
	maxStringLen         = 1 << 20     // 1 MB max string
	maxMetadataKV        = 100_000     // sanity limit on KV count
)

// GGUF metadata value types.
const (
	ggufTypeUint8   uint32 = 0
	ggufTypeInt8    uint32 = 1
	ggufTypeUint16  uint32 = 2
	ggufTypeInt16   uint32 = 3
	ggufTypeUint32  uint32 = 4
	ggufTypeInt32   uint32 = 5
	ggufTypeFloat32 uint32 = 6
	ggufTypeBool    uint32 = 7
	ggufTypeString  uint32 = 8
	ggufTypeArray   uint32 = 9
	ggufTypeUint64  uint32 = 10
	ggufTypeInt64   uint32 = 11
	ggufTypeFloat64 uint32 = 12
)

// ParseGGUF reads a GGUF file header and metadata without reading tensor data.
func ParseGGUF(filePath string) (*model.GGUFMetadata, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("open: %w", err)
	}
	defer f.Close()

	r := bufio.NewReaderSize(f, 64*1024)
	var order binary.ByteOrder = binary.LittleEndian

	// Read and validate magic.
	var magic uint32
	if err := binary.Read(r, order, &magic); err != nil {
		return nil, fmt.Errorf("read magic: %w", err)
	}
	if magic != ggufMagic {
		// Try big-endian interpretation.
		reversed := (magic>>24)&0xFF | (magic>>8)&0xFF00 | (magic<<8)&0xFF0000 | (magic<<24)&0xFF000000
		if reversed == ggufMagic {
			order = binary.BigEndian
		} else {
			return nil, fmt.Errorf("not a GGUF file (magic: 0x%08X)", magic)
		}
	}

	// Read version.
	var version uint32
	if err := binary.Read(r, order, &version); err != nil {
		return nil, fmt.Errorf("read version: %w", err)
	}
	if version < 2 || version > 3 {
		return nil, fmt.Errorf("unsupported GGUF version %d (only v2 and v3 supported)", version)
	}

	// Read tensor count and metadata KV count.
	// v2 uses uint32, v3 uses uint64.
	var tensorCount, kvCount uint64
	if version == 2 {
		var tc, kc uint32
		if err := binary.Read(r, order, &tc); err != nil {
			return nil, fmt.Errorf("read tensor_count v2: %w", err)
		}
		if err := binary.Read(r, order, &kc); err != nil {
			return nil, fmt.Errorf("read kv_count v2: %w", err)
		}
		tensorCount = uint64(tc)
		kvCount = uint64(kc)
	} else {
		if err := binary.Read(r, order, &tensorCount); err != nil {
			return nil, fmt.Errorf("read tensor_count v3: %w", err)
		}
		if err := binary.Read(r, order, &kvCount); err != nil {
			return nil, fmt.Errorf("read kv_count v3: %w", err)
		}
	}

	if kvCount > maxMetadataKV {
		return nil, fmt.Errorf("metadata KV count %d exceeds limit %d", kvCount, maxMetadataKV)
	}

	// Read all metadata KV pairs.
	rawMeta := make(map[string]any, kvCount)
	for i := uint64(0); i < kvCount; i++ {
		key, err := readGGUFString(r, order)
		if err != nil {
			// Return what we have so far on partial read.
			return buildGGUFMetadata(version, tensorCount, rawMeta), fmt.Errorf("read key #%d: %w", i, err)
		}

		var vtype uint32
		if err := binary.Read(r, order, &vtype); err != nil {
			return buildGGUFMetadata(version, tensorCount, rawMeta), fmt.Errorf("read value type for %q: %w", key, err)
		}

		val, err := readGGUFValue(r, vtype, order)
		if err != nil {
			return buildGGUFMetadata(version, tensorCount, rawMeta), fmt.Errorf("read value for %q: %w", key, err)
		}

		rawMeta[key] = val
	}

	return buildGGUFMetadata(version, tensorCount, rawMeta), nil
}

// IsGGUF checks if a file starts with the GGUF magic number.
func IsGGUF(filePath string) bool {
	f, err := os.Open(filePath)
	if err != nil {
		return false
	}
	defer f.Close()

	var magic uint32
	if err := binary.Read(f, binary.LittleEndian, &magic); err != nil {
		return false
	}
	if magic == ggufMagic {
		return true
	}
	// Check big-endian.
	reversed := (magic>>24)&0xFF | (magic>>8)&0xFF00 | (magic<<8)&0xFF0000 | (magic<<24)&0xFF000000
	return reversed == ggufMagic
}

func readGGUFString(r io.Reader, order binary.ByteOrder) (string, error) {
	var length uint64
	if err := binary.Read(r, order, &length); err != nil {
		return "", err
	}
	if length > maxStringLen {
		return "", fmt.Errorf("string length %d exceeds max %d", length, maxStringLen)
	}
	buf := make([]byte, length)
	if _, err := io.ReadFull(r, buf); err != nil {
		return "", err
	}
	return string(buf), nil
}

func readGGUFValue(r io.Reader, vtype uint32, order binary.ByteOrder) (any, error) {
	switch vtype {
	case ggufTypeUint8:
		var v uint8
		return v, binary.Read(r, order, &v)
	case ggufTypeInt8:
		var v int8
		return v, binary.Read(r, order, &v)
	case ggufTypeUint16:
		var v uint16
		return v, binary.Read(r, order, &v)
	case ggufTypeInt16:
		var v int16
		return v, binary.Read(r, order, &v)
	case ggufTypeUint32:
		var v uint32
		return v, binary.Read(r, order, &v)
	case ggufTypeInt32:
		var v int32
		return v, binary.Read(r, order, &v)
	case ggufTypeFloat32:
		var v float32
		return v, binary.Read(r, order, &v)
	case ggufTypeBool:
		var v uint8
		if err := binary.Read(r, order, &v); err != nil {
			return false, err
		}
		return v != 0, nil
	case ggufTypeString:
		return readGGUFString(r, order)
	case ggufTypeArray:
		return readGGUFArray(r, order)
	case ggufTypeUint64:
		var v uint64
		return v, binary.Read(r, order, &v)
	case ggufTypeInt64:
		var v int64
		return v, binary.Read(r, order, &v)
	case ggufTypeFloat64:
		var v float64
		return v, binary.Read(r, order, &v)
	default:
		return nil, fmt.Errorf("unknown GGUF value type %d", vtype)
	}
}

func readGGUFArray(r io.Reader, order binary.ByteOrder) (any, error) {
	var elemType uint32
	if err := binary.Read(r, order, &elemType); err != nil {
		return nil, fmt.Errorf("array elem type: %w", err)
	}

	var count uint64
	if err := binary.Read(r, order, &count); err != nil {
		return nil, fmt.Errorf("array count: %w", err)
	}

	if count > maxArrayLen {
		// Skip the array by reading and discarding values.
		for i := uint64(0); i < count; i++ {
			if _, err := readGGUFValue(r, elemType, order); err != nil {
				return nil, fmt.Errorf("skip large array element %d: %w", i, err)
			}
		}
		return nil, nil // return nil for oversized arrays
	}

	result := make([]any, count)
	for i := uint64(0); i < count; i++ {
		val, err := readGGUFValue(r, elemType, order)
		if err != nil {
			return result[:i], fmt.Errorf("array element %d: %w", i, err)
		}
		result[i] = val
	}
	return result, nil
}

func buildGGUFMetadata(version uint32, tensorCount uint64, raw map[string]any) *model.GGUFMetadata {
	meta := &model.GGUFMetadata{
		Version:     version,
		TensorCount: tensorCount,
		RawMetadata: raw,
		FileType:    model.QuantUnknown,
	}

	// Extract architecture first since other keys are prefixed with it.
	if v, ok := getMetaString(raw, "general.architecture"); ok {
		meta.Architecture = v
	}

	if v, ok := getMetaString(raw, "general.name"); ok {
		meta.Name = v
	}

	if v, ok := getMetaUint(raw, "general.file_type"); ok {
		meta.FileType = model.QuantType(v)
	}

	if v, ok := getMetaString(raw, "tokenizer.ggml.model"); ok {
		meta.TokenizerModel = v
	}

	// Architecture-prefixed keys.
	arch := meta.Architecture
	if arch == "" {
		arch = "llama" // common default
	}

	if v, ok := getMetaUint(raw, arch+".context_length"); ok {
		meta.ContextLength = v
	}
	if v, ok := getMetaUint(raw, arch+".embedding_length"); ok {
		meta.EmbeddingLength = v
	}
	if v, ok := getMetaUint(raw, arch+".block_count"); ok {
		meta.BlockCount = v
	}
	if v, ok := getMetaUint(raw, arch+".attention.head_count"); ok {
		meta.HeadCount = v
	}
	if v, ok := getMetaUint(raw, arch+".attention.head_count_kv"); ok {
		meta.HeadCountKV = v
	}
	if v, ok := getMetaUint(raw, "tokenizer.ggml.vocab_size"); ok {
		meta.VocabSize = v
	}
	// Some files use the array length instead.
	if meta.VocabSize == 0 {
		if arr, ok := raw["tokenizer.ggml.tokens"]; ok {
			if tokens, ok := arr.([]any); ok {
				meta.VocabSize = uint64(len(tokens))
			}
		}
	}
	if v, ok := getMetaFloat(raw, arch+".rope.freq_base"); ok {
		meta.RopeFreqBase = v
	}

	return meta
}

// getMetaString extracts a string value from raw metadata.
func getMetaString(raw map[string]any, key string) (string, bool) {
	v, ok := raw[key]
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

// getMetaUint extracts a uint64 value, handling various integer types.
func getMetaUint(raw map[string]any, key string) (uint64, bool) {
	v, ok := raw[key]
	if !ok {
		// Try alternate key patterns.
		return 0, false
	}
	return toUint64(v)
}

func toUint64(v any) (uint64, bool) {
	switch n := v.(type) {
	case uint8:
		return uint64(n), true
	case int8:
		return uint64(n), true
	case uint16:
		return uint64(n), true
	case int16:
		return uint64(n), true
	case uint32:
		return uint64(n), true
	case int32:
		return uint64(n), true
	case uint64:
		return n, true
	case int64:
		return uint64(n), true
	case float32:
		return uint64(n), true
	case float64:
		return uint64(n), true
	default:
		return 0, false
	}
}

// getMetaFloat extracts a float64 value from raw metadata.
func getMetaFloat(raw map[string]any, key string) (float64, bool) {
	v, ok := raw[key]
	if !ok {
		return 0, false
	}
	switch n := v.(type) {
	case float32:
		return float64(n), true
	case float64:
		return n, true
	case uint32:
		return float64(n), true
	case uint64:
		return float64(n), true
	case int32:
		return float64(n), true
	case int64:
		return float64(n), true
	default:
		return 0, false
	}
}

// MetadataKeysByPrefix returns all raw metadata keys matching a prefix.
func MetadataKeysByPrefix(raw map[string]any, prefix string) []string {
	var keys []string
	for k := range raw {
		if strings.HasPrefix(k, prefix) {
			keys = append(keys, k)
		}
	}
	return keys
}
