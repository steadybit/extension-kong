// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2022 Steadybit GmbH

package kong

import (
	"context"
	"fmt"
	"github.com/kong/go-kong/kong"
	"github.com/steadybit/action-kit/go/action_kit_api/v2"
	"github.com/steadybit/action-kit/go/action_kit_sdk"
	extension_kit "github.com/steadybit/extension-kit"
	"github.com/steadybit/extension-kit/extbuild"
	"github.com/steadybit/extension-kit/extconversion"
	"github.com/steadybit/extension-kong/v2/config"
	"github.com/steadybit/extension-kong/v2/utils"
)

type RequestTerminationAction struct {
}

type RequestTerminationState struct {
	PluginIds    []string
	InstanceName string
	ServiceId    string
	RouteId      string
}

type RequestTerminationConfig struct {
	Consumer    string
	Status      int
	Body        string
	Message     string
	ContentType string
	Trigger     string
}

func NewRequestTerminationAction() action_kit_sdk.Action[RequestTerminationState] {
	return RequestTerminationAction{}
}

var _ action_kit_sdk.Action[RequestTerminationState] = (*RequestTerminationAction)(nil)
var _ action_kit_sdk.ActionWithStop[RequestTerminationState] = (*RequestTerminationAction)(nil)

func (f RequestTerminationAction) NewEmptyState() RequestTerminationState {
	return RequestTerminationState{}
}

func (f RequestTerminationAction) Describe() action_kit_api.ActionDescription {
	return action_kit_api.ActionDescription{
		Id:          "com.steadybit.extension_kong.routes.request_termination",
		Label:       "Terminate requests",
		Description: "Leverage the Kong request-termination plugin to inject HTTP failures for specific Kong routes.",
		Version:     extbuild.GetSemverVersionStringOrUnknown(),
		Icon:        new(RouteIcon),
		TargetSelection: new(action_kit_api.TargetSelection{
			TargetType: RouteTargetID,
			SelectionTemplates: new([]action_kit_api.TargetSelectionTemplate{
				{
					Label:       "Route ID",
					Description: new("Find route by ID"),
					Query:       "kong.route.id=\"\"",
				},
				{
					Label:       "Route name",
					Description: new("Find route by name"),
					Query:       "kong.route.name=\"\"",
				},
			}),
		}),
		Technology:      new("Kong"),
		TimeControl:     action_kit_api.TimeControlExternal,
		Kind:            action_kit_api.Attack,
		ParameterGroups: new([]action_kit_api.ParameterGroup{routeTrafficFilterGroup}),
		Parameters: []action_kit_api.ActionParameter{
			{
				Label:        "Duration",
				Name:         "duration",
				Type:         action_kit_api.ActionParameterTypeDuration,
				Advanced:     new(false),
				Required:     new(true),
				DefaultValue: new("30s"),
			},
			{
				Label:        "HTTP status code",
				Name:         "status",
				Type:         action_kit_api.ActionParameterTypeInteger,
				DefaultValue: new("500"),
				MinValue:     new(100),
				MaxValue:     new(599),
			},
			{
				Label:        "Message",
				Name:         "message",
				Type:         action_kit_api.ActionParameterTypeString,
				DefaultValue: new("Error injected through the Steadybit Kong extension (through the request-termination Kong plugin)"),
				Advanced:     new(true),
				Group:        new(groupResponseDetails),
			},
			{
				Label:       "Content-Type",
				Name:        "contentType",
				Description: new("Content-Type response header to be returned for terminated requests."),
				Type:        action_kit_api.ActionParameterTypeString,
				Advanced:    new(true),
				Group:       new(groupResponseDetails),
			},
			{
				Label:       "Body",
				Name:        "body",
				Description: new("The raw response body to be returned for terminated requests. This is mutually exclusive with the message parameter. A body parameter takes precedence over the message parameter."),
				Type:        action_kit_api.ActionParameterTypeString,
				Advanced:    new(true),
				Group:       new(groupResponseDetails),
			},
			{
				Label:       "Consumer username or ID",
				Name:        "consumer",
				Description: new("You may optionally define for which Kong consumer the traffic should be impacted."),
				Type:        action_kit_api.ActionParameterTypeString,
				Required:    new(false),
				Group:       new(groupTrafficFilter),
			},
			{
				Label:       "Trigger",
				Name:        "trigger",
				Type:        action_kit_api.ActionParameterTypeString,
				Description: new("When not set, the plugin always activates. When set to a string, the plugin will activate exclusively on requests containing either a header or a query parameter that is named the string."),
				Advanced:    new(true),
				Group:       new(groupTrafficFilter),
			},
		},
		Prepare: action_kit_api.MutatingEndpointReference{},
		Start:   action_kit_api.MutatingEndpointReference{},
		Stop:    new(action_kit_api.MutatingEndpointReference{}),
	}
}

func (f RequestTerminationAction) Prepare(_ context.Context, state *RequestTerminationState, request action_kit_api.PrepareActionRequestBody) (*action_kit_api.PrepareResult, error) {
	instanceName := findFirstValue(request.Target.Attributes, "kong.instance.name")
	if instanceName == nil {
		return nil, extension_kit.ToError("Missing target attribute \"kong.instance.name\"", nil)
	}

	instance, err := config.FindInstanceByName(*instanceName)
	if err != nil {
		return nil, extension_kit.ToError(fmt.Sprintf("Failed to find a configured instance named \"%s\"", *instanceName), err)
	}

	requestedServiceId := findFirstValue(request.Target.Attributes, "kong.service.id")
	requestedRouteId := findFirstValue(request.Target.Attributes, "kong.route.id")
	if requestedServiceId == nil {
		return nil, extension_kit.ToError("Missing target attribute \"kong.service.id\"", nil)
	}

	service, err := instance.FindService(requestedServiceId)
	if err != nil {
		return nil, extension_kit.ToError(fmt.Sprintf("Failed to find service \"%s\" within Kong", *requestedServiceId), err)
	}

	var route *kong.Route
	if requestedRouteId != nil {
		route, err = instance.FindRoute(service, requestedRouteId)
		if err != nil {
			return nil, extension_kit.ToError(fmt.Sprintf("Failed to find route \"%s\" within Kong", *requestedRouteId), err)
		}
	}

	var config RequestTerminationConfig
	if err := extconversion.Convert(request.Config, &config); err != nil {
		return nil, extension_kit.ToError("Failed to unmarshal the config", err)
	}

	var consumer *kong.Consumer = nil
	if config.Consumer != "" {
		configuredConsumer := config.Consumer
		if len(configuredConsumer) > 0 {
			consumer, err = instance.FindConsumer(&configuredConsumer)
			if err != nil {
				return nil, extension_kit.ToError(fmt.Sprintf("Failed to find consumer \"%s\" within Kong", configuredConsumer), err)
			}
		}
	}

	kongConfig := kong.Configuration{
		"status_code": config.Status,
	}

	if isDefinedString(config.Body) {
		kongConfig["body"] = config.Body
	} else if isDefinedString(config.Message) {
		kongConfig["message"] = config.Message
	}

	if isDefinedString(config.ContentType) {
		kongConfig["content_type"] = config.ContentType
	}

	if isDefinedString(config.Trigger) {
		kongConfig["trigger"] = config.Trigger
	}

	plugin, err := instance.CreatePluginAtAnyLevel(&kong.Plugin{
		Name:    new("request-termination"),
		Enabled: new(false),
		Tags: utils.Strings([]string{
			"created-by=steadybit",
		}),
		Service:  service,
		Route:    route,
		Consumer: consumer,
		Config:   kongConfig,
	})
	if err != nil {
		return nil, extension_kit.ToError("Failed to create plugin", err)
	}

	var serviceId string
	if service != nil {
		serviceId = *service.ID
	}
	var routeId string
	if route != nil {
		routeId = *route.ID
	}

	state.InstanceName = instance.Name
	state.ServiceId = serviceId
	state.RouteId = routeId
	state.PluginIds = []string{*plugin.ID}

	return nil, nil
}

func (f RequestTerminationAction) Start(_ context.Context, state *RequestTerminationState) (*action_kit_api.StartResult, error) {
	instance, err := config.FindInstanceByName(state.InstanceName)
	if err != nil {
		return nil, extension_kit.ToError(fmt.Sprintf("Failed to find a configured instance named \"%s\"", state.InstanceName), err)
	}

	for _, pluginId := range state.PluginIds {
		// try to update first at route level
		if state.RouteId != "" {
			_, err = instance.UpdatePluginForRoute(&state.RouteId, &kong.Plugin{
				ID:      &pluginId,
				Enabled: new(true),
			})
			if err != nil {
				return nil, extension_kit.ToError(fmt.Sprintf("Failed to enable plugin within Kong for plugin ID \"%s\" at route level", pluginId), err)
			}
		} else if state.ServiceId != "" {
			_, err = instance.UpdatePluginForService(&state.ServiceId, &kong.Plugin{
				ID:      &pluginId,
				Enabled: new(true),
			})
			if err != nil {
				return nil, extension_kit.ToError(fmt.Sprintf("Failed to enable plugin within Kong for plugin ID \"%s\" at service level", pluginId), err)
			}
		}
	}
	return nil, nil
}

func (f RequestTerminationAction) Stop(_ context.Context, state *RequestTerminationState) (*action_kit_api.StopResult, error) {
	instance, err := config.FindInstanceByName(state.InstanceName)
	if err != nil {
		return nil, extension_kit.ToError(fmt.Sprintf("Failed to find a configured instance named \"%s\"", state.InstanceName), err)
	}

	for _, pluginId := range state.PluginIds {
		level := "service"
		if state.RouteId != "" {
			err = instance.DeletePluginForRoute(&state.RouteId, &pluginId)
			level = "route"
		} else if state.ServiceId != "" {
			err = instance.DeletePluginForService(&state.ServiceId, &pluginId)
		}
		if err != nil {
			return nil, extension_kit.ToError(fmt.Sprintf("Failed to delete plugin within Kong for plugin ID \"%s\" at %s level", pluginId, level), err)
		}
	}

	return nil, nil
}

func isDefinedString(v any) bool {
	return v != nil && len(v.(string)) > 0
}

func findFirstValue(attributes map[string][]string, key string) *string {
	if attributes == nil {
		return nil
	}
	if len(attributes[key]) == 0 {
		return nil
	}
	return &attributes[key][0]
}
