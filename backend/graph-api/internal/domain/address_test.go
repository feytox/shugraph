package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func testAddressRules() GroupRules {
	return GroupRules{
		Window: 24 * time.Hour,
		Address: AddressRules{
			MinClients:          4,
			MinDevices:          2,
			BurstWindow:         60 * time.Minute,
			MinCollectorSenders: 2,
		},
	}
}

func TestGroupRules_DetectAddress(t *testing.T) {
	base := time.Date(2026, 11, 19, 18, 0, 0, 0, time.UTC)
	rules := testAddressRules()

	t.Run("detects four clients on multiple devices within burst window", func(t *testing.T) {
		logins := []AddressLogin{
			{EventID: "l1", OccurredAt: base, AccountID: "acc-1", ClientID: "cli-1", DeviceID: "dev-1"},
			{EventID: "l2", OccurredAt: base.Add(4 * time.Minute), AccountID: "acc-2", ClientID: "cli-2", DeviceID: "dev-2"},
			{EventID: "l3", OccurredAt: base.Add(7 * time.Minute), AccountID: "acc-3", ClientID: "cli-3", DeviceID: "dev-3"},
			{EventID: "l4", OccurredAt: base.Add(10 * time.Minute), AccountID: "acc-4", ClientID: "cli-4", DeviceID: "dev-3"},
		}

		group, ok := rules.DetectAddress(logins, base.Add(40*time.Minute))
		require.True(t, ok)
		require.Equal(t, 10, group.BurstMinutes)
		require.Len(t, group.Logins, 4)
	})

	t.Run("ignores single device logins", func(t *testing.T) {
		logins := []AddressLogin{
			{EventID: "l1", OccurredAt: base, AccountID: "acc-1", ClientID: "cli-1", DeviceID: "dev-1"},
			{EventID: "l2", OccurredAt: base.Add(2 * time.Minute), AccountID: "acc-2", ClientID: "cli-2", DeviceID: "dev-1"},
			{EventID: "l3", OccurredAt: base.Add(4 * time.Minute), AccountID: "acc-3", ClientID: "cli-3", DeviceID: "dev-1"},
			{EventID: "l4", OccurredAt: base.Add(6 * time.Minute), AccountID: "acc-4", ClientID: "cli-4", DeviceID: "dev-1"},
		}

		_, ok := rules.DetectAddress(logins, base.Add(6*time.Minute))
		require.False(t, ok)
	})

	t.Run("uses earliest login per client and slides past early noise", func(t *testing.T) {
		logins := []AddressLogin{
			{EventID: "noise", OccurredAt: base.Add(-2 * time.Hour), AccountID: "acc-noise", ClientID: "cli-noise", DeviceID: "dev-noise"},
			{EventID: "l1", OccurredAt: base, AccountID: "acc-1", ClientID: "cli-1", DeviceID: "dev-1"},
			{EventID: "l1-repeat", OccurredAt: base.Add(90 * time.Minute), AccountID: "acc-1b", ClientID: "cli-1", DeviceID: "dev-4"},
			{EventID: "l2", OccurredAt: base.Add(10 * time.Minute), AccountID: "acc-2", ClientID: "cli-2", DeviceID: "dev-2"},
			{EventID: "l3", OccurredAt: base.Add(20 * time.Minute), AccountID: "acc-3", ClientID: "cli-3", DeviceID: "dev-2"},
			{EventID: "l4", OccurredAt: base.Add(30 * time.Minute), AccountID: "acc-4", ClientID: "cli-4", DeviceID: "dev-3"},
		}

		group, ok := rules.DetectAddress(logins, base.Add(90*time.Minute))
		require.True(t, ok)
		require.Equal(t, 30, group.BurstMinutes)
		require.Len(t, group.Logins, 5)
		require.Equal(t, []string{"acc-1", "acc-1b", "acc-2", "acc-3", "acc-4"}, group.AccountIDs())
	})
}

func TestGroupRules_AddressEvidence(t *testing.T) {
	base := time.Date(2026, 11, 19, 18, 0, 0, 0, time.UTC)
	rules := testAddressRules()
	group := AddressGroup{
		Logins: []AddressLogin{
			{EventID: "l1", OccurredAt: base, AccountID: "acc-1", ClientID: "cli-1", DeviceID: "dev-1"},
			{EventID: "l2", OccurredAt: base, AccountID: "acc-2", ClientID: "cli-2", DeviceID: "dev-2"},
			{EventID: "l3", OccurredAt: base, AccountID: "acc-3", ClientID: "cli-3", DeviceID: "dev-3"},
			{EventID: "l4", OccurredAt: base, AccountID: "acc-4", ClientID: "cli-4", DeviceID: "dev-3"},
		},
	}

	t.Run("requires collector with at least two senders", func(t *testing.T) {
		transfers := []AddressTransfer{
			{EventID: "t1", FromAccountID: "acc-1", ToAccountID: "acc-shop"},
			{EventID: "t2", FromAccountID: "acc-2", ToAccountID: "acc-other"},
		}

		_, ok := rules.AddressEvidence(group, transfers)
		require.False(t, ok)
	})

	t.Run("includes member logins and collector transfers", func(t *testing.T) {
		transfers := []AddressTransfer{
			{EventID: "t1", FromAccountID: "acc-1", ToAccountID: "acc-collector"},
			{EventID: "t2", FromAccountID: "acc-2", ToAccountID: "acc-collector"},
			{EventID: "t-noise", FromAccountID: "acc-3", ToAccountID: "acc-shop"},
		}

		evidence, ok := rules.AddressEvidence(group, transfers)
		require.True(t, ok)
		require.Equal(t, []string{"l1", "l2", "l3", "l4", "t1", "t2"}, evidence.EventIDs)
		require.Equal(t, []string{"acc-1", "acc-2", "acc-3", "acc-4", "acc-collector"}, evidence.AccountIDs)
	})
}
