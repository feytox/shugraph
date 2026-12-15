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

		groups := rules.DetectAddress(logins, base.Add(40*time.Minute))
		require.Len(t, groups, 1)
		require.Len(t, groups[0].Logins, 4)
	})

	t.Run("ignores single device logins", func(t *testing.T) {
		logins := []AddressLogin{
			{EventID: "l1", OccurredAt: base, AccountID: "acc-1", ClientID: "cli-1", DeviceID: "dev-1"},
			{EventID: "l2", OccurredAt: base.Add(2 * time.Minute), AccountID: "acc-2", ClientID: "cli-2", DeviceID: "dev-1"},
			{EventID: "l3", OccurredAt: base.Add(4 * time.Minute), AccountID: "acc-3", ClientID: "cli-3", DeviceID: "dev-1"},
			{EventID: "l4", OccurredAt: base.Add(6 * time.Minute), AccountID: "acc-4", ClientID: "cli-4", DeviceID: "dev-1"},
		}

		groups := rules.DetectAddress(logins, base.Add(6*time.Minute))
		require.Empty(t, groups)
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

		groups := rules.DetectAddress(logins, base.Add(90*time.Minute))
		require.Len(t, groups, 1)
		require.Len(t, groups[0].Logins, 5)
		require.Equal(t, []string{"acc-1", "acc-1b", "acc-2", "acc-3", "acc-4"}, AddressAccountIDs(groups))
	})

	t.Run("returns a candidate for each burst on the address", func(t *testing.T) {
		logins := []AddressLogin{
			{EventID: "n1", OccurredAt: base.Add(-5 * time.Hour), AccountID: "acc-n1", ClientID: "cli-n1", DeviceID: "dev-n1"},
			{EventID: "n2", OccurredAt: base.Add(-5*time.Hour + time.Minute), AccountID: "acc-n2", ClientID: "cli-n2", DeviceID: "dev-n2"},
			{EventID: "n3", OccurredAt: base.Add(-5*time.Hour + 2*time.Minute), AccountID: "acc-n3", ClientID: "cli-n3", DeviceID: "dev-n3"},
			{EventID: "n4", OccurredAt: base.Add(-5*time.Hour + 3*time.Minute), AccountID: "acc-n4", ClientID: "cli-n4", DeviceID: "dev-n4"},
			{EventID: "l1", OccurredAt: base, AccountID: "acc-1", ClientID: "cli-1", DeviceID: "dev-1"},
			{EventID: "l2", OccurredAt: base.Add(time.Minute), AccountID: "acc-2", ClientID: "cli-2", DeviceID: "dev-2"},
			{EventID: "l3", OccurredAt: base.Add(2 * time.Minute), AccountID: "acc-3", ClientID: "cli-3", DeviceID: "dev-3"},
			{EventID: "l4", OccurredAt: base.Add(3 * time.Minute), AccountID: "acc-4", ClientID: "cli-4", DeviceID: "dev-3"},
		}

		groups := rules.DetectAddress(logins, base.Add(10*time.Minute))
		require.Len(t, groups, 2)
		require.Equal(t, []string{"acc-1", "acc-2", "acc-3", "acc-4"}, AddressAccountIDs(groups[1:]))
	})
	t.Run("ignores previous day login when counting burst", func(t *testing.T) {
		logins := append(burstLogins(base, "1", "2", "3", "4"), addressLogin(base.Add(-22*time.Hour), "1"))

		groups := rules.DetectAddress(logins, base.Add(30*time.Minute))
		require.Len(t, groups, 1)
		require.Equal(t, base, groups[0].Window.Start)
		require.Len(t, groups[0].Logins, 4)
	})

	t.Run("skips candidates nested in an earlier one", func(t *testing.T) {
		logins := burstLogins(base, "1", "2", "3", "4", "5", "6", "7")

		groups := rules.DetectAddress(logins, base.Add(30*time.Minute))
		require.Len(t, groups, 1)
		require.Len(t, groups[0].Logins, 7)
	})
}

func addressLogin(at time.Time, client string) AddressLogin {
	return AddressLogin{
		EventID:    "login-" + client + at.Format("-02T15:04"),
		OccurredAt: at,
		AccountID:  "acc-" + client,
		ClientID:   "cli-" + client,
		DeviceID:   "dev-" + client,
	}
}

func burstLogins(start time.Time, clients ...string) []AddressLogin {
	logins := make([]AddressLogin, 0, len(clients))
	for minute, client := range clients {
		logins = append(logins, addressLogin(start.Add(time.Duration(minute)*time.Minute), client))
	}

	return logins
}

func addressTransfer(at time.Time, client, toAccountID string) AddressTransfer {
	return AddressTransfer{
		TransferLink: TransferLink{EventID: "transfer-" + client, FromAccountID: "acc-" + client, ToAccountID: toAccountID},
		OccurredAt:   at,
	}
}

func TestGroupRules_BestAddressEvidence(t *testing.T) {
	base := time.Date(2026, 11, 19, 18, 0, 0, 0, time.UTC)
	paidAt := base.Add(70 * time.Minute)
	rules := testAddressRules()
	crowd := burstLogins(base, "1", "2", "3", "4")

	t.Run("requires collector with at least two senders", func(t *testing.T) {
		_, ok := rules.BestAddressEvidence(crowd, []AddressTransfer{
			addressTransfer(paidAt, "1", "acc-shop"),
			addressTransfer(paidAt, "2", "acc-other"),
		}, nil, paidAt)
		require.False(t, ok)
	})

	t.Run("ignores transfers outside group window", func(t *testing.T) {
		_, ok := rules.BestAddressEvidence(crowd, []AddressTransfer{
			addressTransfer(base.Add(-time.Minute), "1", "acc-collector"),
			addressTransfer(paidAt, "2", "acc-collector"),
		}, nil, paidAt)
		require.False(t, ok)
	})

	t.Run("includes member logins and collector transfers", func(t *testing.T) {
		evidence, ok := rules.BestAddressEvidence(crowd, []AddressTransfer{
			addressTransfer(paidAt, "1", "acc-collector"),
			addressTransfer(paidAt, "2", "acc-collector"),
			addressTransfer(paidAt, "3", "acc-shop"),
		}, nil, paidAt)
		require.True(t, ok)
		require.Equal(t, []string{
			"login-1-19T18:00", "login-2-19T18:01", "login-3-19T18:02", "login-4-19T18:03", "transfer-1", "transfer-2",
		}, evidence.EventIDs)
		require.Equal(t, []string{"acc-1", "acc-2", "acc-3", "acc-4", "acc-collector"}, evidence.AccountIDs)
	})

	t.Run("prefers candidate with more senders", func(t *testing.T) {
		logins := append(burstLogins(base, "noise", "1", "2", "3"), addressLogin(base.Add(61*time.Minute), "4"))

		evidence, ok := rules.BestAddressEvidence(logins, []AddressTransfer{
			addressTransfer(paidAt, "1", "acc-collector"),
			addressTransfer(paidAt, "2", "acc-collector"),
			addressTransfer(paidAt, "3", "acc-collector"),
			addressTransfer(paidAt, "4", "acc-collector"),
		}, nil, paidAt)
		require.True(t, ok)
		require.Equal(t, []string{"acc-1", "acc-2", "acc-3", "acc-4", "acc-collector"}, evidence.AccountIDs)
	})

	t.Run("rejects candidate that stretches open group beyond burst window", func(t *testing.T) {
		openGroupLogins := burstLogins(base.Add(5*time.Hour), "5", "6", "7", "8")

		_, ok := rules.BestAddressEvidence(crowd, []AddressTransfer{
			addressTransfer(paidAt, "1", "acc-collector"),
			addressTransfer(paidAt, "2", "acc-collector"),
		}, openGroupLogins, paidAt)
		require.False(t, ok)
	})

	t.Run("checks nested crowd when its window covers a later transfer", func(t *testing.T) {
		logins := append(burstLogins(base, "stranger"), burstLogins(base.Add(10*time.Minute), "1", "2", "3", "4")...)
		earlyPaidAt := base.Add(20 * time.Minute)

		evidence, ok := rules.BestAddressEvidence(logins, []AddressTransfer{
			addressTransfer(base.Add(24*time.Hour+5*time.Minute), "1", "acc-collector"),
			addressTransfer(earlyPaidAt, "2", "acc-collector"),
		}, nil, earlyPaidAt)
		require.True(t, ok)
		require.Equal(t, []string{"acc-1", "acc-2", "acc-3", "acc-4", "acc-collector"}, evidence.AccountIDs)
		require.Subset(t, evidence.EventIDs, []string{"transfer-1", "transfer-2"})
	})
}
