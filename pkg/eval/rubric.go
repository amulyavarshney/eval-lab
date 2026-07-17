package eval

import (
	"fmt"
	"math"
)

const (
	AggregateWeightedMean  = "weighted_mean"
	AggregateGeometricMean = "geometric_mean"
	AggregateMin           = "min"
)

// DefaultRubric returns the standard five-dimension judge rubric.
func DefaultRubric() Rubric {
	return Rubric{
		Name: "default",
		Dimensions: []Dimension{
			{Name: "correctness", Description: "Factual and task correctness vs expected or context", Weight: 0.30, MinScore: 3, Scale: 5},
			{Name: "completeness", Description: "All required aspects addressed", Weight: 0.20, MinScore: 3, Scale: 5},
			{Name: "relevance", Description: "On-topic, no drift across turns", Weight: 0.20, MinScore: 3, Scale: 5},
			{Name: "voice_tone", Description: "Brand/persona/style fit", Weight: 0.15, MinScore: 2, Scale: 5},
			{Name: "hallucination", Description: "No ungrounded claims vs tools/context/ground truth", Weight: 0.15, MinScore: 3, Scale: 5},
		},
		Aggregate: AggregateWeightedMean,
	}
}

// Validate checks rubric weights and dimension configuration.
func (r Rubric) Validate() error {
	if r.Name == "" {
		return fmt.Errorf("rubric name is required")
	}
	if len(r.Dimensions) == 0 {
		return fmt.Errorf("rubric must have at least one dimension")
	}
	var sum float64
	names := make(map[string]bool)
	for _, d := range r.Dimensions {
		if d.Name == "" {
			return fmt.Errorf("dimension name is required")
		}
		if names[d.Name] {
			return fmt.Errorf("duplicate dimension: %s", d.Name)
		}
		names[d.Name] = true
		if d.Weight < 0 {
			return fmt.Errorf("dimension %s: weight must be non-negative", d.Name)
		}
		sum += d.Weight
		scale := d.Scale
		if scale == 0 {
			scale = 5
		}
		if d.MinScore < 0 || d.MinScore > float64(scale) {
			return fmt.Errorf("dimension %s: min_score out of range", d.Name)
		}
	}
	if math.Abs(sum-1.0) > 0.01 {
		return fmt.Errorf("dimension weights must sum to 1.0, got %.4f", sum)
	}
	agg := r.Aggregate
	if agg == "" {
		agg = AggregateWeightedMean
	}
	switch agg {
	case AggregateWeightedMean, AggregateGeometricMean, AggregateMin:
	default:
		return fmt.Errorf("unknown aggregate: %s", agg)
	}
	return nil
}

// AggregateScore computes the overall score from dimension scores.
func (r Rubric) AggregateScore(scores []DimensionScore) float64 {
	if len(scores) == 0 {
		return 0
	}
	dimMap := make(map[string]Dimension)
	for _, d := range r.Dimensions {
		dimMap[d.Name] = d
	}
	agg := r.Aggregate
	if agg == "" {
		agg = AggregateWeightedMean
	}
	switch agg {
	case AggregateMin:
		min := scores[0].Score
		for _, s := range scores[1:] {
			if s.Score < min {
				min = s.Score
			}
		}
		return min
	case AggregateGeometricMean:
		product := 1.0
		var weightSum float64
		for _, s := range scores {
			d, ok := dimMap[s.Name]
			if !ok {
				continue
			}
			product *= math.Pow(s.Score, d.Weight)
			weightSum += d.Weight
		}
		if weightSum == 0 {
			return 0
		}
		return product
	default:
		var total float64
		for _, s := range scores {
			d, ok := dimMap[s.Name]
			if !ok {
				continue
			}
			total += s.Score * d.Weight
		}
		return total
	}
}

// CheckMinScores returns false if any dimension score is below its minimum.
func (r Rubric) CheckMinScores(scores []DimensionScore) bool {
	dimMap := make(map[string]Dimension)
	for _, d := range r.Dimensions {
		dimMap[d.Name] = d
	}
	for _, s := range scores {
		d, ok := dimMap[s.Name]
		if !ok {
			continue
		}
		if d.MinScore > 0 && s.Score < d.MinScore {
			return false
		}
	}
	return true
}
