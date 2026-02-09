package model

import "time"

// Format represents the model file format.
type Format string

const (
	FormatGGUF        Format = "GGUF"
	FormatSafeTensors Format = "SafeTensors"
	FormatUnknown     Format = "Unknown"
)

// SourceApp identifies which AI application owns the model.
type SourceApp string

const (
	SourceOllama         SourceApp = "ollama"
	SourceLMStudio       SourceApp = "lm-studio"
	SourceGPT4All        SourceApp = "gpt4all"
	SourceLocalAI        SourceApp = "localai"
	SourceJan            SourceApp = "jan"
	SourceKoboldCPP      SourceApp = "koboldcpp"
	SourceTextGenWebUI   SourceApp = "text-gen-webui"
	SourceLlamaCPP       SourceApp = "llama.cpp"
	SourceCustom         SourceApp = "custom"
)

// LinkStatus tracks the hardlink/symlink state.
type LinkStatus string

const (
	LinkNone     LinkStatus = "none"
	LinkHard     LinkStatus = "hardlink"
	LinkSymbolic LinkStatus = "symlink"
	LinkFailed   LinkStatus = "failed"
)

// QuantType represents GGUF quantization type (from general.file_type).
type QuantType int

const (
	QuantUnknown       QuantType = -1
	QuantAllF32        QuantType = 0
	QuantMostlyF16     QuantType = 1
	QuantMostlyQ4_0    QuantType = 2
	QuantMostlyQ4_1    QuantType = 3
	QuantMostlyQ4_1F16 QuantType = 4
	QuantMostlyQ8_0    QuantType = 7
	QuantMostlyQ5_0    QuantType = 8
	QuantMostlyQ5_1    QuantType = 9
	QuantMostlyQ2_K    QuantType = 10
	QuantMostlyQ3_K_S  QuantType = 11
	QuantMostlyQ3_K_M  QuantType = 12
	QuantMostlyQ3_K_L  QuantType = 13
	QuantMostlyQ4_K_S  QuantType = 14
	QuantMostlyQ4_K_M  QuantType = 15
	QuantMostlyQ5_K_S  QuantType = 16
	QuantMostlyQ5_K_M  QuantType = 17
	QuantMostlyQ6_K    QuantType = 18
	QuantMostlyIQ2_XXS QuantType = 19
	QuantMostlyIQ2_XS  QuantType = 20
	QuantMostlyIQ3_XXS QuantType = 21
	QuantMostlyIQ1_S   QuantType = 22
	QuantMostlyIQ4_NL  QuantType = 23
	QuantMostlyIQ3_S   QuantType = 24
	QuantMostlyIQ2_S   QuantType = 25
	QuantMostlyIQ4_XS  QuantType = 26
	QuantMostlyIQ1_M   QuantType = 27
	// IQ3_XS is not in the official enum but appears in some files
	QuantMostlyIQ3_XS QuantType = 34
	QuantMostlyBF16    QuantType = 28
	QuantMostlyQ4_0_4_4 QuantType = 29
	QuantMostlyQ4_0_4_8 QuantType = 30
	QuantMostlyQ4_0_8_8 QuantType = 31
	QuantMostlyTQ1_0   QuantType = 32
	QuantMostlyTQ2_0   QuantType = 33
)

var quantNames = map[QuantType]string{
	QuantAllF32:         "F32",
	QuantMostlyF16:      "F16",
	QuantMostlyQ4_0:     "Q4_0",
	QuantMostlyQ4_1:     "Q4_1",
	QuantMostlyQ4_1F16:  "Q4_1_F16",
	QuantMostlyQ8_0:     "Q8_0",
	QuantMostlyQ5_0:     "Q5_0",
	QuantMostlyQ5_1:     "Q5_1",
	QuantMostlyQ2_K:     "Q2_K",
	QuantMostlyQ3_K_S:   "Q3_K_S",
	QuantMostlyQ3_K_M:   "Q3_K_M",
	QuantMostlyQ3_K_L:   "Q3_K_L",
	QuantMostlyQ4_K_S:   "Q4_K_S",
	QuantMostlyQ4_K_M:   "Q4_K_M",
	QuantMostlyQ5_K_S:   "Q5_K_S",
	QuantMostlyQ5_K_M:   "Q5_K_M",
	QuantMostlyQ6_K:     "Q6_K",
	QuantMostlyIQ2_XXS:  "IQ2_XXS",
	QuantMostlyIQ2_XS:   "IQ2_XS",
	QuantMostlyIQ3_XXS:  "IQ3_XXS",
	QuantMostlyIQ1_S:    "IQ1_S",
	QuantMostlyIQ4_NL:   "IQ4_NL",
	QuantMostlyIQ3_S:    "IQ3_S",
	QuantMostlyIQ2_S:    "IQ2_S",
	QuantMostlyIQ4_XS:   "IQ4_XS",
	QuantMostlyIQ1_M:    "IQ1_M",
	QuantMostlyBF16:     "BF16",
	QuantMostlyQ4_0_4_4: "Q4_0_4_4",
	QuantMostlyQ4_0_4_8: "Q4_0_4_8",
	QuantMostlyQ4_0_8_8: "Q4_0_8_8",
	QuantMostlyTQ1_0:    "TQ1_0",
	QuantMostlyTQ2_0:    "TQ2_0",
	QuantMostlyIQ3_XS:   "IQ3_XS",
}

func (q QuantType) String() string {
	if name, ok := quantNames[q]; ok {
		return name
	}
	return "Unknown"
}

// BitsPerWeight returns approximate bits per weight for VRAM estimation.
func (q QuantType) BitsPerWeight() float64 {
	switch q {
	case QuantMostlyIQ1_S:
		return 1.5625
	case QuantMostlyIQ1_M:
		return 1.75
	case QuantMostlyTQ1_0:
		return 1.6875
	case QuantMostlyTQ2_0:
		return 2.0625
	case QuantMostlyIQ2_XXS:
		return 2.0625
	case QuantMostlyIQ2_XS:
		return 2.3125
	case QuantMostlyIQ2_S:
		return 2.5
	case QuantMostlyQ2_K:
		return 2.5625
	case QuantMostlyIQ3_XXS:
		return 3.0625
	case QuantMostlyQ3_K_S:
		return 3.4375
	case QuantMostlyIQ3_S:
		return 3.4375
	case QuantMostlyQ3_K_M:
		return 3.875
	case QuantMostlyIQ3_XS:
		return 3.3125
	case QuantMostlyQ3_K_L:
		return 4.125
	case QuantMostlyIQ4_XS:
		return 4.25
	case QuantMostlyQ4_0, QuantMostlyQ4_0_4_4, QuantMostlyQ4_0_4_8, QuantMostlyQ4_0_8_8:
		return 4.5
	case QuantMostlyQ4_K_S:
		return 4.5
	case QuantMostlyIQ4_NL:
		return 4.5
	case QuantMostlyQ4_1:
		return 5.0
	case QuantMostlyQ4_K_M:
		return 4.6875
	case QuantMostlyQ4_1F16:
		return 5.0
	case QuantMostlyQ5_0:
		return 5.5
	case QuantMostlyQ5_K_S:
		return 5.5
	case QuantMostlyQ5_K_M:
		return 5.6875
	case QuantMostlyQ5_1:
		return 6.0
	case QuantMostlyQ6_K:
		return 6.5625
	case QuantMostlyQ8_0:
		return 8.5
	case QuantMostlyF16, QuantMostlyBF16:
		return 16.0
	case QuantAllF32:
		return 32.0
	default:
		return 4.5 // reasonable default
	}
}

// GGUFMetadata holds GGUF-specific parsed metadata.
type GGUFMetadata struct {
	Version         uint32
	TensorCount     uint64
	Architecture    string
	Name            string
	FileType        QuantType
	ContextLength   uint64
	EmbeddingLength uint64
	BlockCount      uint64
	HeadCount       uint64
	HeadCountKV     uint64
	VocabSize       uint64
	RopeFreqBase    float64
	TokenizerModel  string
	RawMetadata     map[string]any
}

// SafeTensorsMetadata holds SafeTensors-specific parsed metadata.
type SafeTensorsMetadata struct {
	TensorCount    int
	TotalElements  int64
	Dtypes         []string
	DtypeCounts    map[string]int64
	CustomMetadata map[string]string
}

// ModelInfo is the central model representation.
type ModelInfo struct {
	ID       string
	Name     string
	FileName string
	FilePath string

	Format Format
	Source SourceApp

	FileSize int64

	GGUF        *GGUFMetadata
	SafeTensors *SafeTensorsMetadata

	QuantLabel    string
	VRAMEstimate  float64
	ContextLength uint64
	ParamCount    string

	LinkStatus LinkStatus
	LinkedPath string

	DiscoveredAt time.Time
	ModifiedAt   time.Time
}
