package scanner

import (
	"fmt"

	"github.com/JasonDoug/goviewmodels/internal/model"
)

const (
	bytesPerGB = 1024.0 * 1024.0 * 1024.0
)

// EstimateVRAM estimates the VRAM required for inference in GB.
func EstimateVRAM(info *model.ModelInfo) float64 {
	if info.GGUF != nil {
		return estimateVRAMGGUF(info)
	}
	if info.SafeTensors != nil {
		return estimateVRAMSafeTensors(info)
	}
	// Fallback: file size + 20% overhead.
	return float64(info.FileSize) / bytesPerGB * 1.2
}

func estimateVRAMGGUF(info *model.ModelInfo) float64 {
	g := info.GGUF
	modelGB := float64(info.FileSize) / bytesPerGB

	// KV cache estimation.
	var kvCacheGB float64
	if g.BlockCount > 0 && g.EmbeddingLength > 0 && g.ContextLength > 0 {
		// KV cache = 2 (K+V) * layers * embed_dim * context * 2 bytes (FP16)
		kvBytes := float64(2 * g.BlockCount * g.EmbeddingLength * g.ContextLength * 2)

		// GQA ratio: if KV heads < attention heads, KV cache is smaller.
		if g.HeadCountKV > 0 && g.HeadCount > 0 && g.HeadCountKV < g.HeadCount {
			kvBytes *= float64(g.HeadCountKV) / float64(g.HeadCount)
		}

		kvCacheGB = kvBytes / bytesPerGB
	}

	// Overhead for activations, compute graph, buffers (~10%).
	overhead := modelGB * 0.10

	return modelGB + kvCacheGB + overhead
}

func estimateVRAMSafeTensors(info *model.ModelInfo) float64 {
	if info.SafeTensors != nil {
		tensorBytes := EstimateSafeTensorsBytes(info.SafeTensors)
		if tensorBytes > 0 {
			return float64(tensorBytes) / bytesPerGB * 1.2
		}
	}
	return float64(info.FileSize) / bytesPerGB * 1.2
}

// EstimateParamCount estimates parameter count from file size and quantization.
func EstimateParamCount(fileSize int64, quant model.QuantType) int64 {
	bpw := quant.BitsPerWeight()
	if bpw <= 0 {
		bpw = 4.5 // default assumption
	}
	// params = (fileSize_bits) / bits_per_weight
	return int64(float64(fileSize*8) / bpw)
}

// FormatParamCount formats a parameter count as "7B", "1.5B", "70B", etc.
func FormatParamCount(params int64) string {
	switch {
	case params >= 1_000_000_000:
		val := float64(params) / 1e9
		if val >= 10 {
			return fmt.Sprintf("%.0fB", val)
		}
		return fmt.Sprintf("%.1fB", val)
	case params >= 1_000_000:
		return fmt.Sprintf("%.0fM", float64(params)/1e6)
	case params >= 1_000:
		return fmt.Sprintf("%.0fK", float64(params)/1e3)
	default:
		return fmt.Sprintf("%d", params)
	}
}

// VRAMContextTable generates a VRAM estimation table for different context sizes,
// similar to the screenshot reference. Returns rows of [quant, BPW, ctx2k, ctx8k, ...].
func VRAMContextTable(info *model.ModelInfo) []VRAMTableRow {
	if info.GGUF == nil {
		return nil
	}

	g := info.GGUF
	if g.BlockCount == 0 || g.EmbeddingLength == 0 {
		return nil
	}

	// Estimate base parameter count from current quant and file size.
	params := EstimateParamCount(info.FileSize, g.FileType)

	contexts := []uint64{2048, 8192, 16384, 32768, 49152, 65536}

	// For each quantization type, estimate VRAM at each context length.
	quants := []model.QuantType{
		model.QuantMostlyIQ1_S, model.QuantMostlyIQ2_XXS, model.QuantMostlyIQ2_XS,
		model.QuantMostlyIQ2_S, model.QuantMostlyQ2_K,
		model.QuantMostlyIQ3_XXS, model.QuantMostlyIQ3_XS, model.QuantMostlyQ3_K_S,
		model.QuantMostlyQ3_K_M, model.QuantMostlyQ3_K_L,
		model.QuantMostlyIQ4_XS, model.QuantMostlyQ4_0, model.QuantMostlyQ4_K_S,
		model.QuantMostlyQ4_K_M,
		model.QuantMostlyQ5_0, model.QuantMostlyQ5_K_S, model.QuantMostlyQ5_K_M,
		model.QuantMostlyQ6_K, model.QuantMostlyQ8_0,
	}

	var rows []VRAMTableRow
	for _, q := range quants {
		bpw := q.BitsPerWeight()
		modelSizeGB := float64(params) * bpw / 8.0 / bytesPerGB

		row := VRAMTableRow{
			Quant: q.String(),
			BPW:   bpw,
		}

		for _, ctx := range contexts {
			kvBytes := float64(2*g.BlockCount*g.EmbeddingLength*ctx*2) / bytesPerGB
			if g.HeadCountKV > 0 && g.HeadCount > 0 && g.HeadCountKV < g.HeadCount {
				kvBytes *= float64(g.HeadCountKV) / float64(g.HeadCount)
			}
			total := modelSizeGB + kvBytes + modelSizeGB*0.10
			row.ContextVRAM = append(row.ContextVRAM, ContextVRAM{
				Context: ctx,
				Total:   total,
				Model:   modelSizeGB,
				KVCache: kvBytes,
			})
		}

		rows = append(rows, row)
	}

	return rows
}

// VRAMTableRow represents one row of the VRAM estimation table.
type VRAMTableRow struct {
	Quant       string
	BPW         float64
	ContextVRAM []ContextVRAM
}

// ContextVRAM holds VRAM estimates for a specific context length.
type ContextVRAM struct {
	Context uint64
	Total   float64
	Model   float64
	KVCache float64
}
