package scanner

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"sort"

	"github.com/JasonDoug/goviewmodels/internal/model"
)

const (
	maxSafeTensorsHeader = 100 * 1024 * 1024 // 100 MB
)

// safeTensorInfo represents a single tensor in the JSON header.
type safeTensorInfo struct {
	Dtype       string  `json:"dtype"`
	Shape       []int64 `json:"shape"`
	DataOffsets [2]int64 `json:"data_offsets"`
}

var dtypeBytes = map[string]int{
	"F64":  8,
	"F32":  4,
	"F16":  2,
	"BF16": 2,
	"I64":  8,
	"I32":  4,
	"I16":  2,
	"I8":   1,
	"U8":   1,
	"BOOL": 1,
}

// ParseSafeTensors reads a SafeTensors file header and returns metadata.
func ParseSafeTensors(filePath string) (*model.SafeTensorsMetadata, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("open: %w", err)
	}
	defer f.Close()

	// Read header length (first 8 bytes, little-endian uint64).
	var headerLen uint64
	if err := binary.Read(f, binary.LittleEndian, &headerLen); err != nil {
		return nil, fmt.Errorf("read header length: %w", err)
	}

	if headerLen == 0 {
		return &model.SafeTensorsMetadata{}, nil
	}

	if headerLen > maxSafeTensorsHeader {
		return nil, fmt.Errorf("header length %d exceeds max %d", headerLen, maxSafeTensorsHeader)
	}

	// Verify header doesn't exceed file size.
	info, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("stat: %w", err)
	}
	if int64(headerLen)+8 > info.Size() {
		return nil, fmt.Errorf("header length %d + 8 exceeds file size %d", headerLen, info.Size())
	}

	// Read JSON header.
	headerBuf := make([]byte, headerLen)
	if _, err := f.Read(headerBuf); err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}

	// Parse as map of raw JSON messages.
	var rawHeader map[string]json.RawMessage
	if err := json.Unmarshal(headerBuf, &rawHeader); err != nil {
		return nil, fmt.Errorf("parse header JSON: %w", err)
	}

	meta := &model.SafeTensorsMetadata{
		DtypeCounts:    make(map[string]int64),
		CustomMetadata: make(map[string]string),
	}

	// Extract __metadata__ section if present.
	if metaRaw, ok := rawHeader["__metadata__"]; ok {
		var customMeta map[string]string
		if err := json.Unmarshal(metaRaw, &customMeta); err == nil {
			meta.CustomMetadata = customMeta
		}
		delete(rawHeader, "__metadata__")
	}

	// Parse tensor entries.
	dtypeSet := make(map[string]bool)
	for _, tensorRaw := range rawHeader {
		var ti safeTensorInfo
		if err := json.Unmarshal(tensorRaw, &ti); err != nil {
			continue // skip unparseable entries
		}

		meta.TensorCount++
		dtypeSet[ti.Dtype] = true

		// Compute element count (product of shape dimensions).
		elements := int64(1)
		for _, dim := range ti.Shape {
			if dim > 0 {
				elements *= dim
			}
		}
		meta.TotalElements += elements
		meta.DtypeCounts[ti.Dtype] += elements
	}

	// Collect unique dtypes sorted.
	for dtype := range dtypeSet {
		meta.Dtypes = append(meta.Dtypes, dtype)
	}
	sort.Strings(meta.Dtypes)

	return meta, nil
}

// EstimateSafeTensorsBytes estimates total tensor data size from metadata.
func EstimateSafeTensorsBytes(meta *model.SafeTensorsMetadata) int64 {
	var total int64
	for dtype, count := range meta.DtypeCounts {
		bytesPerElem := dtypeBytes[dtype]
		if bytesPerElem == 0 {
			bytesPerElem = 2 // default to FP16
		}
		total += count * int64(bytesPerElem)
	}
	return total
}
