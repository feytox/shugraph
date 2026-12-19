package domain

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

type GroupScheme string

const (
	GroupSchemeFarm    GroupScheme = "farm"
	GroupSchemeAddress GroupScheme = "address"
	GroupSchemeChain   GroupScheme = "chain"
	GroupSchemeRing    GroupScheme = "ring"
)

func AllGroupSchemes() []GroupScheme {
	return []GroupScheme{
		GroupSchemeFarm,
		GroupSchemeAddress,
		GroupSchemeChain,
		GroupSchemeRing,
	}
}

type GroupRules struct {
	Window  time.Duration
	Farm    FarmRules
	Chain   ChainRules
	Address AddressRules
	Ring    RingRules
	Risk    RiskRules
}

type TimeWindow struct {
	Start time.Time
	End   time.Time
}

func (w TimeWindow) Contains(t time.Time) bool {
	return !t.Before(w.Start) && !t.After(w.End)
}

type GroupStats struct {
	FirstEventAt  time.Time
	LastEventAt   time.Time
	AccountsCount int
	TotalAmount   int64
}

type SchemeFeatures struct {
	Farm    *FarmFeatures    `json:"farm,omitempty"`
	Address *AddressFeatures `json:"address,omitempty"`
	Chain   *ChainFeatures   `json:"chain,omitempty"`
	Ring    *RingFeatures    `json:"ring,omitempty"`
}

type FarmFeatures struct {
	ClientsCount int `json:"clients_count"`
}

type AddressFeatures struct {
	ClientsCount int `json:"clients_count"`
	DevicesCount int `json:"devices_count"`
	BurstMinutes int `json:"burst_minutes"`
}

type ChainFeatures struct {
	HopsCount        int `json:"hops_count"`
	PreservedPercent int `json:"preserved_percent"`
}

type RingFeatures struct {
	RoundsCount      int `json:"rounds_count"`
	PreservedPercent int `json:"preserved_percent"`
}

type RiskLevel string

const (
	RiskLevelLow    RiskLevel = "low"
	RiskLevelMedium RiskLevel = "medium"
	RiskLevelHigh   RiskLevel = "high"
)

type Risk struct {
	Score int
	Parts json.RawMessage
	Level RiskLevel
}

type GroupStatus string

const (
	GroupStatusNew      GroupStatus = "new"
	GroupStatusApproved GroupStatus = "approved"
	GroupStatusDeclined GroupStatus = "declined"
)

type Group struct {
	ID            uuid.UUID
	Scheme        GroupScheme
	Status        GroupStatus
	RiskScore     int
	RiskParts     json.RawMessage
	Features      json.RawMessage
	RiskLevel     RiskLevel
	DetectedAt    time.Time
	FirstEventAt  time.Time
	LastEventAt   time.Time
	AccountsCount int
	TotalAmount   int64
	IsFrozen      bool
	Decision      *Decision
}

type Decision struct {
	Comment        string
	DecidedAt      time.Time
	DecisionAuthor DecisionAuthor
}

type Account struct {
	ID       string
	ClientID string
}

var (
	ErrGroupNotFound = errors.New("group not found")
	ErrGroupResolved = errors.New("group already resolved")
)

type GroupCursor struct {
	DetectedAt time.Time
	ID         uuid.UUID
}

func (g Group) SpanMinutes() int {
	return wholeMinutesBetween(g.FirstEventAt, g.LastEventAt)
}

func (s GroupStats) SpanMinutes() int {
	return wholeMinutesBetween(s.FirstEventAt, s.LastEventAt)
}

func wholeMinutesBetween(from, to time.Time) int {
	return int(to.Sub(from) / time.Minute)
}

func (g Group) Cursor() GroupCursor {
	return GroupCursor{DetectedAt: g.DetectedAt, ID: g.ID}
}

type GroupFilter struct {
	Status  *GroupStatus
	Schemes []GroupScheme
	After   *GroupCursor
	Limit   int
}

type DecisionAuthor struct {
	Login string
	Name  string
}

type GroupSolution struct {
	Status  GroupStatus
	Comment string
	Author  DecisionAuthor
}

type accountSet map[string]struct{}

func (s accountSet) has(account string) bool {
	_, ok := s[account]
	return ok
}
