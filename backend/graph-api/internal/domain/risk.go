package domain

import "encoding/json"

const maxRiskScore = 100

type RiskStep[T any] struct {
	From  int
	Value T
}

type RiskSteps[T any] []RiskStep[T]

func (s RiskSteps[T]) At(n int) T {
	var value T

	for _, step := range s {
		if n < step.From {
			break
		}

		value = step.Value
	}

	return value
}

type RiskRules struct {
	Levels             RiskSteps[RiskLevel]
	SpeedBySpanMinutes RiskSteps[int]
	Farm               FarmRiskRules
	Chain              ChainRiskRules
}

type FarmRiskRules struct {
	SchemePoints    int
	ClientsPoints   RiskSteps[int]
	CollectorPoints int
}

type ChainRiskRules struct {
	SchemePoints    int
	HopsPoints      RiskSteps[int]
	PreservedPoints RiskSteps[int]
}

type FarmFacts struct {
	ClientsCount int
	HasCollector bool
}

type farmRiskParts struct {
	Scheme    int `json:"scheme"`
	Speed     int `json:"speed"`
	Clients   int `json:"clients"`
	Collector int `json:"collector"`
}

type chainRiskParts struct {
	Scheme    int `json:"scheme"`
	Speed     int `json:"speed"`
	Hops      int `json:"hops"`
	Preserved int `json:"preserved"`
}

func (r RiskRules) ScoreFarm(stats GroupStats, facts FarmFacts) Risk {
	parts := farmRiskParts{
		Scheme:  r.Farm.SchemePoints,
		Speed:   r.SpeedBySpanMinutes.At(stats.SpanMinutes()),
		Clients: r.Farm.ClientsPoints.At(facts.ClientsCount),
	}

	if facts.HasCollector {
		parts.Collector = r.Farm.CollectorPoints
	}

	return r.buildRisk(parts.Scheme+parts.Speed+parts.Clients+parts.Collector, parts)
}

func (r RiskRules) ScoreChain(stats GroupStats, features ChainFeatures) Risk {
	parts := chainRiskParts{
		Scheme:    r.Chain.SchemePoints,
		Speed:     r.SpeedBySpanMinutes.At(stats.SpanMinutes()),
		Hops:      r.Chain.HopsPoints.At(features.HopsCount),
		Preserved: r.Chain.PreservedPoints.At(features.PreservedPercent),
	}

	return r.buildRisk(parts.Scheme+parts.Speed+parts.Hops+parts.Preserved, parts)
}

func (r RiskRules) buildRisk(total int, parts any) Risk {
	score := min(maxRiskScore, total)

	return Risk{
		Score: score,
		Parts: mustJSON(parts),
		Level: r.Levels.At(score),
	}
}

func mustJSON(v any) json.RawMessage {
	data, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}

	return data
}
