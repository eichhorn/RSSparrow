package ai

import (
	"context"
	"math"
	"strings"
)

// Embed restores input order and rejects incomplete or incompatible batches.
func (c Client) Embed(ctx context.Context, inputs []string) ([][]float32, error) {
	if len(inputs) == 0 || len(inputs) > 8 || strings.TrimSpace(c.Embedding) == "" || c.Local() && strings.Contains(strings.ToLower(c.Embedding), "cloud") {
		return nil, ErrConfig
	}
	var result struct {
		Data []struct {
			Index     *int
			Embedding []float32
		}
	}
	if err := c.do(ctx, "/embeddings", map[string]any{"model": c.Embedding, "input": inputs, "encoding_format": "float"}, &result); err != nil {
		return nil, err
	}
	if len(result.Data) != len(inputs) {
		return nil, ErrProvider
	}
	out := make([][]float32, len(inputs))
	for _, row := range result.Data {
		v := row.Embedding
		if row.Index == nil || *row.Index < 0 || *row.Index >= len(out) || out[*row.Index] != nil || len(v) < 2 || len(v) > 8192 || len(v) != len(result.Data[0].Embedding) {
			return nil, ErrProvider
		}
		var norm float64
		for _, x := range v {
			norm += float64(x) * float64(x)
		}
		if norm == 0 {
			return nil, ErrProvider
		}
		norm = math.Sqrt(norm)
		for i, x := range v {
			v[i] = float32(float64(x) / norm)
		}
		out[*row.Index] = v
	}
	return out, nil
}
