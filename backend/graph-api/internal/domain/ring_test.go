package domain

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

var ringStart = time.Date(2026, 11, 17, 20, 0, 0, 0, time.UTC)

func testRingRules() GroupRules {
	return GroupRules{
		Window: 24 * time.Hour,
		Ring: RingRules{
			MinAccounts:         3,
			MaxAccounts:         5,
			MinRounds:           2,
			MinPreservedPercent: 90,
			MaxPreservedPercent: 110,
		},
	}
}

func ringTransfer(eventID string, minute int, from, to string, amount int64) RingTransfer {
	return RingTransfer{
		TransferLink: TransferLink{EventID: eventID, FromAccountID: from, ToAccountID: to},
		OccurredAt:   ringStart.Add(time.Duration(minute) * time.Minute),
		Amount:       amount,
	}
}

func abcRound(eventIDs [3]string, minute int) []RingTransfer {
	return []RingTransfer{
		ringTransfer(eventIDs[0], minute, "a", "b", 100),
		ringTransfer(eventIDs[1], minute+9, "b", "c", 98),
		ringTransfer(eventIDs[2], minute+17, "c", "a", 97),
	}
}

func TestGroupRules_DetectRing(t *testing.T) {
	firstRound := abcRound([3]string{"1", "2", "3"}, 0)
	secondRound := abcRound([3]string{"4", "5", "6"}, 40)

	tests := []struct {
		name          string
		accounts      []string
		transfers     []RingTransfer
		eventID       string
		wantEvents    []string
		wantPreserved int
	}{
		{
			name:          "two rounds",
			transfers:     slices.Concat(firstRound, secondRound),
			eventID:       "6",
			wantEvents:    []string{"1", "2", "3", "4", "5", "6"},
			wantPreserved: 97,
		},
		{
			name:      "single round",
			transfers: firstRound,
			eventID:   "3",
		},
		{
			name:      "event outside of counted rounds",
			transfers: slices.Concat(firstRound, secondRound, []RingTransfer{ringTransfer("7", 70, "a", "b", 100)}),
			eventID:   "7",
		},
		{
			name: "second round runs backwards from another account with other amounts",
			transfers: slices.Concat(firstRound, []RingTransfer{
				ringTransfer("4", 40, "b", "a", 200),
				ringTransfer("5", 41, "a", "c", 200),
				ringTransfer("6", 42, "c", "b", 200),
			}),
			eventID:       "6",
			wantEvents:    []string{"1", "2", "3", "4", "5", "6"},
			wantPreserved: 99,
		},
		{
			name: "transfer precedes previous hop",
			transfers: slices.Concat(firstRound, []RingTransfer{
				ringTransfer("4", 45, "a", "b", 100),
				ringTransfer("5", 40, "b", "c", 100),
				ringTransfer("6", 50, "c", "a", 100),
			}),
			eventID: "6",
		},
		{
			name: "amount drops inside round",
			transfers: slices.Concat(firstRound, []RingTransfer{
				ringTransfer("4", 40, "a", "b", 100),
				ringTransfer("5", 41, "b", "c", 1),
				ringTransfer("6", 42, "c", "a", 100),
			}),
			eventID: "6",
		},
		{
			name: "returned less than minimum",
			transfers: slices.Concat(firstRound, []RingTransfer{
				ringTransfer("4", 40, "a", "b", 100),
				ringTransfer("5", 41, "b", "c", 94),
				ringTransfer("6", 42, "c", "a", 89),
			}),
			eventID: "6",
		},
		{
			name:     "intermediate amount exceeds first transfer limit",
			accounts: []string{"a", "b", "c", "d"},
			transfers: []RingTransfer{
				ringTransfer("1", 0, "a", "b", 100),
				ringTransfer("2", 1, "b", "c", 110),
				ringTransfer("3", 2, "c", "d", 121),
				ringTransfer("4", 3, "d", "a", 110),
				ringTransfer("5", 10, "a", "b", 100),
				ringTransfer("6", 11, "b", "c", 110),
				ringTransfer("7", 12, "c", "d", 121),
				ringTransfer("8", 13, "d", "a", 110),
			},
			eventID:       "8",
			wantEvents:    []string{"1", "2", "3", "4", "5", "6", "7", "8"},
			wantPreserved: 110,
		},
		{
			name:      "rounds do not fit into window",
			transfers: slices.Concat(firstRound, abcRound([3]string{"4", "5", "6"}, 24*60-16)),
			eventID:   "6",
		},
		{
			name:          "rounds fill the window exactly",
			transfers:     slices.Concat(firstRound, abcRound([3]string{"4", "5", "6"}, 24*60-17)),
			eventID:       "6",
			wantEvents:    []string{"1", "2", "3", "4", "5", "6"},
			wantPreserved: 97,
		},
		{
			name: "all transfers at the same minute returning limit amounts",
			transfers: []RingTransfer{
				ringTransfer("1", 0, "a", "b", 100),
				ringTransfer("2", 0, "b", "c", 100),
				ringTransfer("3", 0, "c", "a", 90),
				ringTransfer("4", 0, "a", "b", 100),
				ringTransfer("5", 0, "b", "c", 100),
				ringTransfer("6", 0, "c", "a", 90),
			},
			eventID:       "6",
			wantEvents:    []string{"1", "2", "3", "4", "5", "6"},
			wantPreserved: 90,
		},
		{
			name:          "equal last transfer prefers smaller first event id",
			transfers:     slices.Concat(firstRound, secondRound, []RingTransfer{ringTransfer("0", 4, "a", "b", 105)}),
			eventID:       "6",
			wantEvents:    []string{"0", "2", "3", "4", "5", "6"},
			wantPreserved: 94,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accounts := tt.accounts
			if accounts == nil {
				accounts = []string{"a", "b", "c"}
			}

			rings := detectRings(accounts, tt.transfers, nil, tt.eventID)
			if tt.wantEvents == nil {
				require.Empty(t, rings)
				return
			}

			require.Len(t, rings, 1)
			ring := rings[0]

			require.Equal(t, GroupEvidence{EventIDs: tt.wantEvents, AccountIDs: accounts}, ring.Evidence())
			require.Equal(t, RingFacts{
				RoundsCount:      2,
				AccountsCount:    len(accounts),
				PreservedPercent: tt.wantPreserved,
			}, ring.Facts())
		})
	}
}

func detectRings(accountIDs []string, transfers []RingTransfer, openRounds []RingRound, eventID string) []Ring {
	var openRings []OpenRing
	if openRounds != nil {
		openRings = []OpenRing{{GroupID: uuid.New(), AccountIDs: accountIDs, Rounds: openRounds}}
	}

	event := transfers[slices.IndexFunc(transfers, func(transfer RingTransfer) bool { return transfer.EventID == eventID })]
	candidates := []RingCandidate{{accountIDs: accountIDs, transfers: transfers}}

	return testRingRules().DetectRings(candidates, openRings, eventID, event.OccurredAt)
}

func TestGroupRules_DetectRingsKeepsCountedRounds(t *testing.T) {
	accounts := []string{"a", "b", "c"}
	openRounds := []RingRound{abcRound([3]string{"1", "2", "3"}, 0), abcRound([3]string{"4", "5", "6"}, 40)}
	lateFasterReturn := ringTransfer("late", 12, "c", "a", 97)
	transfers := append(slices.Concat(openRounds...), lateFasterReturn)

	require.Empty(t, detectRings(accounts, transfers, openRounds, "late"))

	transfers = append(transfers, abcRound([3]string{"7", "8", "9"}, 80)...)

	rings := detectRings(accounts, transfers, openRounds, "9")
	require.Len(t, rings, 1)
	require.True(t, rings[0].HasOpenGroup)
	require.Equal(t, []string{"7", "8", "9"}, rings[0].Evidence().EventIDs)
	require.Equal(t, 3, rings[0].Facts().RoundsCount)
}

func TestGroupRules_DetectRingsAddsRoundBetweenCountedOnes(t *testing.T) {
	openRounds := []RingRound{abcRound([3]string{"1", "2", "3"}, 0), abcRound([3]string{"4", "5", "6"}, 40)}
	transfers := append(slices.Concat(openRounds...), abcRound([3]string{"7", "8", "9"}, 20)...)

	rings := detectRings([]string{"a", "b", "c"}, transfers, openRounds, "8")
	require.Len(t, rings, 1)
	require.Equal(t, []string{"7", "8", "9"}, rings[0].Evidence().EventIDs)
}

func TestGroupRules_DetectRingsChainsWindowsThroughMiddleRound(t *testing.T) {
	transfers := slices.Concat(
		abcRound([3]string{"1", "2", "3"}, 0),
		abcRound([3]string{"4", "5", "6"}, 20*60),
		abcRound([3]string{"7", "8", "9"}, 40*60),
	)

	rings := detectRings([]string{"a", "b", "c"}, transfers, nil, "5")
	require.Len(t, rings, 1)
	require.Equal(t, 3, rings[0].Facts().RoundsCount)
}

func TestRingRules_CandidatesDropTransfersToOutsiders(t *testing.T) {
	round := abcRound([3]string{"1", "2", "3"}, 0)
	transfers := append(slices.Clone(round), ringTransfer("4", 1, "a", "outsider", 100))

	candidates := testRingRules().Ring.Candidates(transfers, round[0].TransferLink)
	require.Len(t, candidates, 1)
	require.ElementsMatch(t, round, candidates[0].transfers)
}

func BenchmarkGroupRules_DetectRings(b *testing.B) {
	const transfersPerLink = 1000

	cases := []struct {
		name        string
		eventAmount int64
		eventSecond int
	}{
		{name: "no round possible", eventAmount: 1, eventSecond: 2 * transfersPerLink},
		{name: "event after others", eventAmount: 100, eventSecond: 2 * transfersPerLink},
		{name: "event between others", eventAmount: 100, eventSecond: transfersPerLink},
		{name: "event before others", eventAmount: 100, eventSecond: 0},
	}

	for _, tt := range cases {
		b.Run(tt.name, func(b *testing.B) {
			transfers := make([]RingTransfer, 0, 2*transfersPerLink+1)
			at := func(second int) time.Time { return ringStart.Add(time.Duration(second) * 40 * time.Second) }

			for i := range transfersPerLink {
				returned := ringTransfer(fmt.Sprintf("return-%04d", i), 0, "c", "a", 100)
				returned.OccurredAt = at(i)
				passed := ringTransfer(fmt.Sprintf("pass-%04d", i), 0, "b", "c", 100)
				passed.OccurredAt = at(transfersPerLink + i)
				transfers = append(transfers, returned, passed)
			}

			event := ringTransfer("event", 0, "a", "b", tt.eventAmount)
			event.OccurredAt = at(tt.eventSecond)
			transfers = append(transfers, event)

			for b.Loop() {
				detectRings([]string{"a", "b", "c"}, transfers, nil, "event")
			}
		})
	}
}

func TestRingRules_AccountSets(t *testing.T) {
	transfers := []RingTransfer{
		ringTransfer("1", 0, "a", "b", 100),
		ringTransfer("2", 0, "b", "a", 100),
		ringTransfer("3", 0, "b", "c", 100),
		ringTransfer("4", 0, "c", "a", 100),
		ringTransfer("5", 0, "c", "d", 100),
		ringTransfer("6", 0, "d", "e", 100),
		ringTransfer("7", 0, "e", "a", 100),
		ringTransfer("8", 0, "e", "f", 100),
		ringTransfer("9", 0, "f", "a", 100),
	}

	require.Equal(t, [][]string{{"a", "b", "c"}, {"a", "b", "c", "d", "e"}},
		testRingRules().Ring.accountSets(transfers, transfers[0].TransferLink))
}
