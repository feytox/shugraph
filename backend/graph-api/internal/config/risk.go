package config

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/feytox/shugraph/backend/graph-api/internal/domain"
)

type Risk struct {
	LevelByScore             levelByScore   `env:"RISK_LEVEL_BY_SCORE" envDefault:"0:low,60:medium,75:high"`
	SpeedPointsBySpanMinutes pointsFromZero `env:"RISK_SPEED_POINTS_BY_SPAN_MINUTES" envDefault:"0:20,11:15,31:10,61:5,181:0"`
	Farm                     FarmRisk       `envPrefix:"RISK_FARM_"`
	Address                  AddressRisk    `envPrefix:"RISK_ADDRESS_"`
	Ring                     RingRisk       `envPrefix:"RISK_RING_"`
	Chain                    ChainRisk      `envPrefix:"RISK_CHAIN_"`
}

type FarmRisk struct {
	SchemePoints    int               `env:"SCHEME_POINTS" envDefault:"50"`
	PointsByClients pointsByThreshold `env:"POINTS_BY_CLIENTS" envDefault:"3:0,4:5,5:10,6:15"`
	CollectorPoints int               `env:"COLLECTOR_POINTS" envDefault:"10"`
}

type AddressRisk struct {
	SchemePoints    int               `env:"SCHEME_POINTS" envDefault:"40"`
	PointsByClients pointsByThreshold `env:"POINTS_BY_CLIENTS" envDefault:"4:0,5:10,7:15"`
	PointsByDevices pointsByThreshold `env:"POINTS_BY_DEVICES" envDefault:"2:0,3:5,5:10"`
	PointsByBurst   pointsFromZero    `env:"POINTS_BY_BURST" envDefault:"0:10,11:5,31:0"`
}

type RingRisk struct {
	SchemePoints             int               `env:"SCHEME_POINTS" envDefault:"65"`
	PointsByRounds           pointsByThreshold `env:"POINTS_BY_ROUNDS" envDefault:"2:0,3:10,4:15"`
	PointsByAccounts         pointsByThreshold `env:"POINTS_BY_ACCOUNTS" envDefault:"3:0,4:5,5:10"`
	PointsByPreservedPercent pointsByThreshold `env:"POINTS_BY_PRESERVED_PERCENT" envDefault:"90:0,93:5,96:10,99:15"`
}

type ChainRisk struct {
	ChainSchemePoints      int               `env:"SCHEME_POINTS" envDefault:"55"`
	ChainPointsByHops      pointsByThreshold `env:"POINTS_BY_HOPS" envDefault:"3:0,4:10,5:15"`
	ChainPointsByPreserved pointsByThreshold `env:"POINTS_BY_PRESERVED" envDefault:"90:0,93:5,96:10,99:15"`
}

func (r Risk) Rules() domain.RiskRules {
	return domain.RiskRules{
		Levels:             domain.RiskSteps[domain.RiskLevel](r.LevelByScore),
		SpeedBySpanMinutes: domain.RiskSteps[int](r.SpeedPointsBySpanMinutes),
		Farm: domain.FarmRiskRules{
			SchemePoints:    r.Farm.SchemePoints,
			ClientsPoints:   domain.RiskSteps[int](r.Farm.PointsByClients),
			CollectorPoints: r.Farm.CollectorPoints,
		},
		Address: domain.AddressRiskRules{
			SchemePoints:  r.Address.SchemePoints,
			ClientsPoints: domain.RiskSteps[int](r.Address.PointsByClients),
			DevicesPoints: domain.RiskSteps[int](r.Address.PointsByDevices),
			BurstPoints:   domain.RiskSteps[int](r.Address.PointsByBurst),
		},
		Ring: domain.RingRiskRules{
			SchemePoints:    r.Ring.SchemePoints,
			RoundsPoints:    domain.RiskSteps[int](r.Ring.PointsByRounds),
			AccountsPoints:  domain.RiskSteps[int](r.Ring.PointsByAccounts),
			PreservedPoints: domain.RiskSteps[int](r.Ring.PointsByPreservedPercent),
		},
		Chain: domain.ChainRiskRules{
			SchemePoints:    r.Chain.ChainSchemePoints,
			HopsPoints:      domain.RiskSteps[int](r.Chain.ChainPointsByHops),
			PreservedPoints: domain.RiskSteps[int](r.Chain.ChainPointsByPreserved),
		},
	}
}

type pointsByThreshold domain.RiskSteps[int]

func (t *pointsByThreshold) UnmarshalText(text []byte) error {
	steps, err := parseSteps(string(text), strconv.Atoi)
	if err != nil {
		return err
	}

	*t = pointsByThreshold(steps)

	return nil
}

type pointsFromZero domain.RiskSteps[int]

func (t *pointsFromZero) UnmarshalText(text []byte) error {
	steps, err := parseStepsFromZero(string(text), strconv.Atoi)
	if err != nil {
		return err
	}

	*t = pointsFromZero(steps)

	return nil
}

type levelByScore domain.RiskSteps[domain.RiskLevel]

func (t *levelByScore) UnmarshalText(text []byte) error {
	steps, err := parseStepsFromZero(string(text), parseRiskLevel)
	if err != nil {
		return err
	}

	*t = levelByScore(steps)

	return nil
}

var riskLevels = []domain.RiskLevel{domain.RiskLevelLow, domain.RiskLevelMedium, domain.RiskLevelHigh}

func parseRiskLevel(text string) (domain.RiskLevel, error) {
	level := domain.RiskLevel(text)
	if !slices.Contains(riskLevels, level) {
		return "", fmt.Errorf("unknown risk level %q, want one of %v", text, riskLevels)
	}

	return level, nil
}

var errStepsMustStartAtZero = errors.New("risk steps must start at 0")

func parseStepsFromZero[T any](text string, parseValue func(string) (T, error)) (domain.RiskSteps[T], error) {
	steps, err := parseSteps(text, parseValue)
	if err != nil {
		return nil, err
	}

	if steps[0].From != 0 {
		return nil, errStepsMustStartAtZero
	}

	return steps, nil
}

func parseSteps[T any](text string, parseValue func(string) (T, error)) (domain.RiskSteps[T], error) {
	pairs := strings.Split(text, ",")
	steps := make(domain.RiskSteps[T], 0, len(pairs))

	for _, pair := range pairs {
		step, err := parseStep(strings.TrimSpace(pair), parseValue)
		if err != nil {
			return nil, err
		}

		if len(steps) > 0 && step.From <= steps[len(steps)-1].From {
			return nil, fmt.Errorf("risk step %q: thresholds must increase, %d goes after %d", pair, step.From, steps[len(steps)-1].From)
		}

		steps = append(steps, step)
	}

	return steps, nil
}

func parseStep[T any](pair string, parseValue func(string) (T, error)) (domain.RiskStep[T], error) {
	threshold, value, ok := strings.Cut(pair, ":")
	if !ok {
		return domain.RiskStep[T]{}, fmt.Errorf("risk step %q: want threshold:value", pair)
	}

	from, err := strconv.Atoi(threshold)
	if err != nil {
		return domain.RiskStep[T]{}, fmt.Errorf("risk step %q: threshold: %w", pair, err)
	}

	parsed, err := parseValue(value)
	if err != nil {
		return domain.RiskStep[T]{}, fmt.Errorf("risk step %q: value: %w", pair, err)
	}

	return domain.RiskStep[T]{From: from, Value: parsed}, nil
}
