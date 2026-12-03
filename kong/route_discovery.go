// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2022 Steadybit GmbH

package kong

import (
	"context"
	"errors"
	"fmt"
	"github.com/rs/zerolog/log"
	"github.com/steadybit/discovery-kit/go/discovery_kit_api"
	"github.com/steadybit/discovery-kit/go/discovery_kit_commons"
	"github.com/steadybit/discovery-kit/go/discovery_kit_sdk"
	"github.com/steadybit/extension-kit/extbuild"
	"github.com/steadybit/extension-kong/v2/config"
	"time"
)

type routeDiscovery struct {
}

var (
	_ discovery_kit_sdk.TargetDescriber = (*routeDiscovery)(nil)
)

func NewRouteDiscovery() discovery_kit_sdk.TargetDiscovery {
	discovery := &routeDiscovery{}
	return discovery_kit_sdk.NewCachedTargetDiscovery(discovery,
		discovery_kit_sdk.WithRefreshTargetsNow(),
		discovery_kit_sdk.WithRefreshTargetsInterval(context.Background(), 5*time.Minute),
	)
}

func (d *routeDiscovery) Describe() discovery_kit_api.DiscoveryDescription {
	return discovery_kit_api.DiscoveryDescription{
		Id: RouteTargetID,
		Discover: discovery_kit_api.DescribingEndpointReferenceWithCallInterval{
			CallInterval: new("5m"),
		},
	}
}

func (*routeDiscovery) DescribeTarget() discovery_kit_api.TargetDescription {
	return discovery_kit_api.TargetDescription{
		Id:       RouteTargetID,
		Label:    discovery_kit_api.PluralLabel{One: "Kong route", Other: "Kong routes"},
		Category: new("API gateway"),
		Version:  extbuild.GetSemverVersionStringOrUnknown(),
		Icon:     new(RouteIcon),
		Table: discovery_kit_api.Table{
			Columns: []discovery_kit_api.Column{
				{Attribute: "kong.instance.name"},
				{Attribute: "kong.route.name"},
				{Attribute: "kong.route.id"},
				{Attribute: "kong.service.name"},
				{Attribute: "kong.route.tag"},
				{Attribute: "kong.route.host"},
				{Attribute: "kong.route.method"},
				{Attribute: "kong.route.path"},
			},
			OrderBy: []discovery_kit_api.OrderBy{
				{
					Attribute: "kong.route.name",
					Direction: "ASC",
				},
			},
		},
	}
}

func (*routeDiscovery) DiscoverTargets(_ context.Context) ([]discovery_kit_api.Target, error) {
	var targets = make([]discovery_kit_api.Target, 0, 1000)
	var errs []error
	for _, instance := range config.Instances {
		instanceTargets, err := getRouteTargets(&instance)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		targets = append(targets, instanceTargets...)
	}
	// Only fail when no instance could be discovered: a partial failure keeps the targets of the healthy instances.
	if len(errs) > 0 && len(errs) == len(config.Instances) {
		return nil, errors.Join(errs...)
	}
	return targets, nil
}

func getRouteTargets(instance *config.Instance) ([]discovery_kit_api.Target, error) {
	services, err := instance.GetServices()
	if err != nil {
		log.Err(err).Msgf("Failed to get services from Kong instance %s (%s)", instance.Name, instance.BaseUrl)
		return nil, fmt.Errorf("failed to get services from Kong instance %s (%s): %w", instance.Name, instance.BaseUrl, err)
	}

	targets := make([]discovery_kit_api.Target, 0, len(services)*10)
	for _, service := range services {
		routes, _, err := instance.GetRoutesForService(service.ID)
		if err != nil {
			log.Err(err).Msgf("Failed to get routes from Kong instance %s (%s) for service %s (%s)", instance.Name, instance.BaseUrl, *service.Name, *service.ID)
			continue
		}

		for _, route := range routes {
			attributes := make(map[string][]string)
			attributes["kong.instance.name"] = []string{instance.Name}
			if route.ID != nil {
				attributes["kong.route.id"] = []string{*route.ID}
			}
			if route.Name != nil {
				attributes["kong.route.name"] = []string{*route.Name}
				attributes["steadybit.label"] = []string{*route.Name}
			}
			attributes["kong.service.id"] = []string{*service.ID}
			attributes["kong.service.name"] = []string{*service.Name}

			for _, path := range route.Paths {
				attributes["kong.route.path"] = append(attributes["kong.route.path"], *path)
			}
			for _, host := range route.Hosts {
				attributes["kong.route.host"] = append(attributes["kong.route.host"], *host)
			}
			for _, tag := range route.Tags {
				attributes["kong.route.tag"] = append(attributes["kong.route.tag"], *tag)
			}
			for _, method := range route.Methods {
				attributes["kong.route.method"] = append(attributes["kong.route.method"], *method)
			}

			if route.ID != nil && route.Name != nil {
				targets = append(targets, discovery_kit_api.Target{
					Id:         fmt.Sprintf("%s-%s", instance.Name, *route.ID),
					Label:      *route.Name,
					TargetType: RouteTargetID,
					Attributes: attributes,
				})
			}

		}
	}
	return discovery_kit_commons.ApplyAttributeExcludes(targets, config.Config.DiscoveryAttributesExcludesRoute), nil
}
