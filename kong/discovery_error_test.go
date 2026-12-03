// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Steadybit GmbH

package kong

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/steadybit/extension-kong/v2/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDiscoveryReportsErrorWhenEveryInstanceFails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer server.Close()

	previous := config.Instances
	t.Cleanup(func() { config.Instances = previous })
	config.Instances = []config.Instance{{Name: "broken", BaseUrl: server.URL}}

	services, err := (&serviceDiscovery{}).DiscoverTargets(context.Background())
	require.ErrorContains(t, err, "failed to get services from Kong instance broken")
	assert.Nil(t, services)

	routes, err := (&routeDiscovery{}).DiscoverTargets(context.Background())
	require.ErrorContains(t, err, "failed to get services from Kong instance broken")
	assert.Nil(t, routes)
}
