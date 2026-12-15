package domain

import (
	"slices"
	"testing"
	"time"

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

			ring, ok := testRingRules().DetectRing(accounts, tt.transfers, nil, tt.eventID)
			require.Equal(t, tt.wantEvents != nil, ok)

			if !ok {
				return
			}

			require.Equal(t, GroupEvidence{EventIDs: tt.wantEvents, AccountIDs: accounts}, ring.Evidence())
			require.Equal(t, RingFacts{
				RoundsCount:      2,
				AccountsCount:    len(accounts),
				PreservedPercent: tt.wantPreserved,
			}, ring.Facts())
		})
	}
}

func TestGroupRules_DetectRingKeepsGroupedRounds(t *testing.T) {
	accounts := []string{"a", "b", "c"}
	grouped := slices.Concat(abcRound([3]string{"1", "2", "3"}, 0), abcRound([3]string{"4", "5", "6"}, 40))
	lateFasterReturn := ringTransfer("late", 12, "c", "a", 97)
	transfers := append(slices.Clone(grouped), lateFasterReturn)

	_, ok := testRingRules().DetectRing(accounts, transfers, grouped, "late")
	require.False(t, ok)

	transfers = append(transfers, abcRound([3]string{"7", "8", "9"}, 80)...)

	ring, ok := testRingRules().DetectRing(accounts, transfers, grouped, "9")
	require.True(t, ok)
	require.Equal(t, []string{"1", "2", "3", "4", "5", "6", "7", "8", "9"}, ring.Evidence().EventIDs)
	require.Equal(t, 3, ring.Facts().RoundsCount)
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
		testRingRules().Ring.AccountSets(transfers, transfers[0].TransferLink))
}
