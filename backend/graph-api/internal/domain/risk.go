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
	Address            AddressRiskRules
	Ring               RingRiskRules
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

type AddressRiskRules struct {
	SchemePoints  int
	ClientsPoints RiskSteps[int]
	DevicesPoints RiskSteps[int]
	BurstPoints   RiskSteps[int]
}

type AddressFacts struct {
	ClientsCount int
	DevicesCount int
	BurstMinutes int
}

type addressRiskParts struct {
	Scheme  int `json:"scheme"`
	Speed   int `json:"speed"`
	Clients int `json:"clients"`
	Devices int `json:"devices"`
	Burst   int `json:"burst"`
}

func (r RiskRules) ScoreAddress(stats GroupStats, facts AddressFacts) Risk {
	parts := addressRiskParts{
		Scheme:  r.Address.SchemePoints,
		Speed:   r.SpeedBySpanMinutes.At(stats.SpanMinutes()),
		Clients: r.Address.ClientsPoints.At(facts.ClientsCount),
		Devices: r.Address.DevicesPoints.At(facts.DevicesCount),
		Burst:   r.Address.BurstPoints.At(facts.BurstMinutes),
	}

	score := min(maxRiskScore, parts.Scheme+parts.Speed+parts.Clients+parts.Devices+parts.Burst)

	return Risk{
		Score: score,
		Parts: mustJSON(parts),
		Level: r.Levels.At(score),
	}
}

type RingRiskRules struct {
	SchemePoints    int
	RoundsPoints    RiskSteps[int]
	AccountsPoints  RiskSteps[int]
	PreservedPoints RiskSteps[int]
}

type RingFacts struct {
	RoundsCount      int
	AccountsCount    int
	PreservedPercent int
}

type ringRiskParts struct {
	Scheme    int `json:"scheme"`
	Speed     int `json:"speed"`
	Rounds    int `json:"rounds"`
	Accounts  int `json:"accounts"`
	Preserved int `json:"preserved"`
}

func (r RiskRules) ScoreRing(stats GroupStats, facts RingFacts) Risk {
	parts := ringRiskParts{
		Scheme:    r.Ring.SchemePoints,
		Speed:     r.SpeedBySpanMinutes.At(stats.SpanMinutes()),
		Rounds:    r.Ring.RoundsPoints.At(facts.RoundsCount),
		Accounts:  r.Ring.AccountsPoints.At(facts.AccountsCount),
		Preserved: r.Ring.PreservedPoints.At(facts.PreservedPercent),
	}

	score := min(maxRiskScore, parts.Scheme+parts.Speed+parts.Rounds+parts.Accounts+parts.Preserved)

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
