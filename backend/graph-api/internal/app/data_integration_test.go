//go:build integration

package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const (
	adminCleanupPath = "/api/v1/admin/data/cleanup"
	adminResetPath   = "/api/v1/admin/data/reset"
)

type dataCleanupResponse struct {
	DeletedGroups int64 `json:"deleted_groups"`
	DeletedEvents int64 `json:"deleted_events"`
}

func TestDataCleanup_FullPeriodDeletesUnresolvedGroupAndReplays(t *testing.T) {
	clearEventTables(t)

	sc := loadScenario(t, "device_farm")
	playScenario(t, sc)

	var res dataCleanupResponse
	require.Equal(t, http.StatusOK, postAdminJSON(t, adminCleanupPath, "{}", &res))
	require.Equal(t, int64(1), res.DeletedGroups)
	require.Equal(t, int64(len(sc.Events)), res.DeletedEvents)
	require.Empty(t, storedGroups(t))

	playScenario(t, sc)
	require.Equal(t, expectedGroups(t, sc), storedGroups(t))
}

func TestDataCleanup_PreservesResolvedGroupAndDeletesUnresolved(t *testing.T) {
	clearEventTables(t)

	sc := loadScenario(t, "device_farm")
	playScenario(t, sc)

	var list groupList
	require.Equal(t, http.StatusOK, getJSON(t, groupsPath, &list))
	require.Len(t, list.Items, 1)

	resolvedID := list.Items[0].ID
	approveFarm(t, resolvedID)

	putLogins(t, "extra-device", 20, "extra-c1", "extra-c2", "extra-c3")

	require.Equal(t, http.StatusOK, getJSON(t, groupsPath, &list))
	require.Len(t, list.Items, 2)

	expectedGroupEvents := len(sc.Expected.Groups[0].EventIDs)
	expectedDeletedEvents := int64(len(sc.Events) - expectedGroupEvents + 3)

	var res dataCleanupResponse
	require.Equal(t, http.StatusOK, postAdminJSON(t, adminCleanupPath, "{}", &res))
	require.Equal(t, int64(1), res.DeletedGroups)
	require.Equal(t, expectedDeletedEvents, res.DeletedEvents)

	require.Equal(t, http.StatusOK, getJSON(t, groupsPath, &list))
	require.Len(t, list.Items, 1)
	require.Equal(t, resolvedID, list.Items[0].ID)
	require.Equal(t, "approved", string(list.Items[0].Status))

	rows := countEventRows(t)
	require.Equal(t, expectedGroupEvents, rows["events"])
}

func TestDataCleanup_PeriodDeletesOnlyMatchingGroup(t *testing.T) {
	clearEventTables(t)

	putLogins(t, "dev-in-period", 0, "in-c1", "in-c2", "in-c3")
	putLogins(t, "dev-out-period", 120, "out-c1", "out-c2", "out-c3")
	require.Len(t, storedGroups(t), 2)

	var res dataCleanupResponse

	status := postAdminJSON(t, adminCleanupPath, map[string]time.Time{
		"from": eventTime,
		"to":   eventTime.Add(10 * time.Minute),
	}, &res)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, int64(1), res.DeletedGroups)
	require.Equal(t, int64(3), res.DeletedEvents)

	require.Len(t, storedGroups(t), 1)
	require.Equal(t, 3, countEventRows(t)["events"])
}

func TestDataCleanup_OutsidePeriodAndInvalidPeriod(t *testing.T) {
	clearEventTables(t)

	sc := loadScenario(t, "device_farm")
	playScenario(t, sc)

	outsideFrom := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	outsideTo := outsideFrom.Add(time.Hour)

	var res dataCleanupResponse

	status := postAdminJSON(t, adminCleanupPath, map[string]time.Time{
		"from": outsideFrom,
		"to":   outsideTo,
	}, &res)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, int64(0), res.DeletedGroups)
	require.Equal(t, int64(0), res.DeletedEvents)
	require.Len(t, storedGroups(t), 1)

	invalidPeriods := []map[string]time.Time{
		{"from": outsideFrom, "to": outsideFrom},
		{"from": outsideTo, "to": outsideFrom},
	}
	for _, body := range invalidPeriods {
		require.Equal(t, http.StatusUnprocessableEntity, postAdminJSON(t, adminCleanupPath, body, nil))
	}

	require.Len(t, storedGroups(t), 1)
	require.Equal(t, len(sc.Events), countEventRows(t)["events"])
}

func TestDataReset_DeletesAllIncludingResolvedAndGraphEntities(t *testing.T) {
	clearEventTables(t)

	sc := loadScenario(t, "device_farm")
	playScenario(t, sc)

	var list groupList
	require.Equal(t, http.StatusOK, getJSON(t, groupsPath, &list))
	require.Len(t, list.Items, 1)

	approveFarm(t, list.Items[0].ID)

	var res dataCleanupResponse
	require.Equal(t, http.StatusOK, postAdminJSON(t, adminResetPath, nil, &res))
	require.Equal(t, int64(1), res.DeletedGroups)
	require.Equal(t, int64(len(sc.Events)), res.DeletedEvents)

	require.Empty(t, storedGroups(t))
	require.Equal(t, map[string]int{
		"clients":           0,
		"accounts":          0,
		"devices":           0,
		"network_addresses": 0,
		"events":            0,
		"transfers":         0,
		"login_events":      0,
	}, countEventRows(t))

	playScenario(t, sc)
	require.Equal(t, expectedGroups(t, sc), storedGroups(t))

	require.Equal(t, http.StatusOK, getJSON(t, groupsPath, &list))
	require.Len(t, list.Items, 1)
	require.Equal(t, "new", string(list.Items[0].Status))
}

func approveFarm(t *testing.T, groupID string) {
	t.Helper()

	resp := patchSolution(t, groupID, `{"status":"approved","decision_comment":"confirmed farm"}`, map[string]string{
		"Remote-User": remoteUser,
		"Remote-Name": remoteName,
	})
	defer func() { _ = resp.Body.Close() }()

	require.Equal(t, http.StatusOK, resp.StatusCode)
}

func postAdminJSON(t *testing.T, path string, body any, out any) int {
	t.Helper()

	var payload []byte

	switch v := body.(type) {
	case nil:
	case string:
		payload = []byte(v)
	default:
		var err error

		payload, err = json.Marshal(v)
		require.NoError(t, err)
	}

	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, serverURL+path, bytes.NewReader(payload))
	require.NoError(t, err)

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	defer func() { _ = resp.Body.Close() }()

	if out != nil && resp.StatusCode == http.StatusOK {
		require.NoError(t, json.NewDecoder(resp.Body).Decode(out))
	}

	return resp.StatusCode
}
