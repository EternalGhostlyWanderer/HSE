package domain

import (
	"fmt"
	"math"
)

type ScoringStrategy interface {
	Compute(results []CriterionResult) (Percent, error)
	GetName() string
}

// WeightedAverageStrategy: неоцененные критерии считаются нулем
type WeightedAverageStrategy struct{}

func (WeightedAverageStrategy) GetName() string {
	return "weighted-average (неоценённый = 0)"
}

func (WeightedAverageStrategy) Compute(results []CriterionResult) (Percent, error) {
	return weighted(results, false)
}

// GradedOnlyStrategy: неоцененные критерии игнорируются

type GradedOnlyStrategy struct{}

func (GradedOnlyStrategy) GetName() string {
	return "weighted-average (только оцененные)"
}

func (GradedOnlyStrategy) Compute(results []CriterionResult) (Percent, error) {
	return weighted(results, true)
}

func weighted(results []CriterionResult, skipUngraded bool) (Percent, error) {
	var sum, totalWeight float64
	for _, r := range results {
		if !r.graded && skipUngraded {
			continue
		}
		totalWeight += r.weight.GetValue()
		if r.graded {
			sum += r.weight.GetValue() * r.score.GetValue() / r.maxScore.GetValue()
		}
	}
	if totalWeight == 0 {
		return NewPercent(0)
	}
	return NewPercent(sum / totalWeight * 100)
}

// RoundingStrategy — GoF Decorator (структурный): оборачивает любую стратегию
// и округляет ее результат. Так же можно добавить штраф, бонус и т.д., не трогая базовые стратегии.
type RoundingStrategy struct {
	inner    ScoringStrategy
	decimals int
}

func NewRoundingStrategy(inner ScoringStrategy, decimals int) (*RoundingStrategy, error) {
	if inner == nil {
		return nil, ErrNilStrategy
	}
	if decimals < 0 {
		decimals = 0
	}
	return &RoundingStrategy{inner: inner, decimals: decimals}, nil
}

func (r *RoundingStrategy) GetName() string {
	return fmt.Sprintf("%s + округление до %d зн.", r.inner.GetName(), r.decimals)
}

func (r *RoundingStrategy) Compute(results []CriterionResult) (Percent, error) {
	p, err := r.inner.Compute(results)
	if err != nil {
		return Percent{}, err
	}
	k := math.Pow(10, float64(r.decimals))
	return NewPercent(math.Round(p.GetValue()*k) / k)
}
