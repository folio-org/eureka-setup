package managementsvc

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/folio-org/eureka-setup/eureka-cli/constant"
	apperrors "github.com/folio-org/eureka-setup/eureka-cli/errors"
	"github.com/folio-org/eureka-setup/eureka-cli/helpers"
	"github.com/folio-org/eureka-setup/eureka-cli/models"
)

// ManagementTenantEntitlementManager defines the interface for tenant entitlement management operations
type ManagementTenantEntitlementManager interface {
	GetTenantEntitlements(tenantName string, includeModules bool) (models.TenantEntitlementResponse, error)
	CreateTenantEntitlement(consortiumName string, tenantType constant.TenantType) error
	CreateTenantEntitlementForApplication(consortiumName string, tenantType constant.TenantType, applicationID string) error
	UpgradeTenantEntitlement(consortiumName string, tenantType constant.TenantType, newApplicationID string) error
	RemoveTenantEntitlements(consortiumName string, tenantType constant.TenantType, purgeSchemas bool) error
	RemoveTenantEntitlementsForApplication(consortiumName string, tenantType constant.TenantType, applicationID string, purgeSchemas bool) error
}

func (ms *ManagementSvc) GetTenantEntitlements(tenantName string, includeModules bool) (models.TenantEntitlementResponse, error) {
	requestURL := ms.Action.GetRequestURL(constant.KongPort, fmt.Sprintf("/entitlements?tenant=%s&includeModules=%t", tenantName, includeModules))
	headers, err := helpers.SecureOkapiApplicationJSONHeaders(ms.Action.KeycloakMasterAccessToken)
	if err != nil {
		return models.TenantEntitlementResponse{}, err
	}

	var response models.TenantEntitlementResponse
	if err := ms.HTTPClient.GetRetryReturnStruct(requestURL, headers, &response); err != nil {
		return models.TenantEntitlementResponse{}, err
	}

	return response, nil
}

func (ms *ManagementSvc) CreateTenantEntitlement(consortiumName string, tenantType constant.TenantType) error {
	return ms.CreateTenantEntitlementForApplication(consortiumName, tenantType, ms.Action.ConfigApplicationID)
}

func (ms *ManagementSvc) CreateTenantEntitlementForApplication(consortiumName string, tenantType constant.TenantType, applicationID string) error {
	tenantParameters, err := ms.TenantSvc.GetEntitlementTenantParameters(consortiumName)
	if err != nil {
		return err
	}

	tenants, err := ms.GetTenants(consortiumName, tenantType)
	if err != nil {
		return err
	}

	requestURL := ms.Action.GetRequestURL(constant.KongPort, fmt.Sprintf("/entitlements?purgeOnRollback=true&ignoreErrors=false&async=false&tenantParameters=%s", tenantParameters))
	headers, err := helpers.SecureOkapiApplicationJSONHeaders(ms.Action.KeycloakMasterAccessToken)
	if err != nil {
		return err
	}
	return ms.entitleConfigTenants(tenants, func(tenantName, tenantID string) (bool, error) {
		existingEntitlements, err := ms.GetTenantEntitlements(tenantName, false)
		if err != nil {
			return false, err
		}
		for _, e := range existingEntitlements.Entitlements {
			if e.ApplicationID == applicationID {
				slog.Info(ms.Action.Name, "text", "Tenant entitlement already exists, skipping", "tenant", tenantName)
				return false, nil
			}
		}

		payload, err := json.Marshal(map[string]any{
			"tenantId":     tenantID,
			"applications": []string{applicationID},
		})
		if err != nil {
			return false, err
		}

		var decodedResponse models.TenantEntitlementResponse
		if err := ms.HTTPClient.PostReturnStruct(requestURL, payload, headers, &decodedResponse); err != nil {
			return apperrors.IsResponseBodyInvalid(err), err
		}
		slog.Info(ms.Action.Name, "text", "Created tenant entitlement", "tenant", tenantName, "flowId", decodedResponse.FlowID)

		if err := ms.waitForEntitlementFlow(tenantName, decodedResponse.FlowID, headers); err != nil {
			return true, err
		}
		time.Sleep(constant.CreateTenantEntitlementWait)

		return true, nil
	})
}

func (ms *ManagementSvc) UpgradeTenantEntitlement(consortiumName string, tenantType constant.TenantType, newApplicationID string) error {
	tenantParameters, err := ms.TenantSvc.GetEntitlementTenantParameters(consortiumName)
	if err != nil {
		return err
	}

	tenants, err := ms.GetTenants(consortiumName, tenantType)
	if err != nil {
		return err
	}

	requestURL := ms.Action.GetRequestURL(constant.KongPort, fmt.Sprintf("/entitlements?async=false&tenantParameters=%s", tenantParameters))
	headers, err := helpers.SecureApplicationJSONHeaders(ms.Action.KeycloakMasterAccessToken)
	if err != nil {
		return err
	}

	return ms.entitleConfigTenants(tenants, func(tenantName, tenantID string) (bool, error) {
		payload, err := json.Marshal(map[string]any{
			"tenantId":     tenantID,
			"applications": []string{newApplicationID},
		})
		if err != nil {
			return false, err
		}

		var decodedResponse models.TenantEntitlementResponse
		if err := ms.HTTPClient.PutReturnStruct(requestURL, payload, headers, &decodedResponse); err != nil {
			return apperrors.IsResponseBodyInvalid(err), err
		}
		slog.Info(ms.Action.Name, "text", "Upgraded tenant entitlement", "tenant", tenantName, "flowId", decodedResponse.FlowID)

		return true, ms.waitForEntitlementFlow(tenantName, decodedResponse.FlowID, headers)
	})
}

// entitleConfigTenants runs entitle for each configured tenant in turn; entitle reports whether its request was
// accepted, which a 2xx response with an unreadable body counts as. Once a request has been accepted, every error is returned as an EntitlementAppliedError, so that
// callers keep the applications a tenant may now be entitled to.
func (ms *ManagementSvc) entitleConfigTenants(tenants []any, entitle func(tenantName, tenantID string) (bool, error)) error {
	applied := false
	for _, value := range tenants {
		entry := value.(map[string]any)
		tenantName := helpers.GetString(entry, "name")
		if !helpers.HasTenant(tenantName, ms.Action.ConfigTenants) {
			continue
		}

		accepted, err := entitle(tenantName, helpers.GetString(entry, "id"))
		applied = applied || accepted
		if err != nil {
			if applied {
				return apperrors.EntitlementApplied(err)
			}
			return err
		}
	}

	return nil
}

// waitForEntitlementFlow polls the flow until it has a terminal status. It sets no deadline of its own: the
// manager fails a flow whose events stay unconfirmed for ASYNC_CONFIRMATION_TIMEOUT.
func (ms *ManagementSvc) waitForEntitlementFlow(tenantName, flowID string, headers map[string]string) error {
	if flowID == "" {
		return apperrors.EntitlementFlowIDMissing(tenantName)
	}

	var (
		requestURL  = ms.Action.GetRequestURL(constant.KongPort, fmt.Sprintf("/entitlement-flows/%s?includeStages=true", flowID))
		start       = time.Now()
		failedPolls = 0
	)
	slog.Info(ms.Action.Name, "text", "Waiting for entitlement flow", "tenant", tenantName, "flowId", flowID)
	for {
		body, err := ms.HTTPClient.GetReturnRawBytes(requestURL, headers)
		if err != nil {
			failedPolls++
			if failedPolls >= constant.EntitlementFlowMaxFailedPolls {
				return apperrors.EntitlementFlowPollFailed(flowID, failedPolls, err)
			}
			slog.Warn(ms.Action.Name, "text", "Entitlement flow status request failed", "flowId", flowID, "count", failedPolls, "max", constant.EntitlementFlowMaxFailedPolls, "error", err)
			time.Sleep(constant.EntitlementFlowPollWait)
			continue
		}
		failedPolls = 0

		var flow models.EntitlementFlow
		if err := json.Unmarshal(body, &flow); err != nil {
			return apperrors.EntitlementFlowResponseInvalid(flowID, err)
		}
		switch flow.Status {
		case constant.FlowQueued, constant.FlowInProgress:
			time.Sleep(constant.EntitlementFlowPollWait)
		case constant.FlowFinished:
			slog.Info(ms.Action.Name, "text", "Entitlement flow finished", "tenant", tenantName, "flowId", flowID, "elapsed", time.Since(start).Round(time.Second))
			return nil
		case constant.FlowFailed, constant.FlowCancelled, constant.FlowCancellationFailed:
			return apperrors.EntitlementFlowFailed(tenantName, flowID, flow.Status, getFailedFlowStages(flow))
		default:
			return apperrors.EntitlementFlowStatusUnknown(flowID, flow.Status)
		}
	}
}

func getFailedFlowStages(flow models.EntitlementFlow) []apperrors.FailedFlowStage {
	stages := flow.Stages
	for _, applicationFlow := range flow.ApplicationFlows {
		stages = append(stages, applicationFlow.Stages...)
	}

	var failedStages []apperrors.FailedFlowStage
	for _, stage := range stages {
		if stage.Status != constant.FlowFailed && stage.Status != constant.FlowCancellationFailed {
			continue
		}
		failedStages = append(failedStages, apperrors.FailedFlowStage{
			Name:         stage.Name,
			Status:       stage.Status,
			ErrorType:    stage.ErrorType,
			ErrorMessage: stage.ErrorMessage,
		})
	}

	return failedStages
}

func (ms *ManagementSvc) RemoveTenantEntitlements(consortiumName string, tenantType constant.TenantType, purgeSchemas bool) error {
	return ms.RemoveTenantEntitlementsForApplication(consortiumName, tenantType, ms.Action.ConfigApplicationID, purgeSchemas)
}

func (ms *ManagementSvc) RemoveTenantEntitlementsForApplication(consortiumName string, tenantType constant.TenantType, applicationID string, purgeSchemas bool) error {
	tenants, err := ms.GetTenants(consortiumName, tenantType)
	if err != nil {
		return err
	}

	requestURL := ms.Action.GetRequestURL(constant.KongPort, fmt.Sprintf("/entitlements?purge=%t&ignoreErrors=false", purgeSchemas))
	headers, err := helpers.SecureOkapiApplicationJSONHeaders(ms.Action.KeycloakMasterAccessToken)
	if err != nil {
		return err
	}

	for _, value := range tenants {
		entry := value.(map[string]any)
		tenantName := helpers.GetString(entry, "name")
		if !helpers.HasTenant(tenantName, ms.Action.ConfigTenants) {
			continue
		}
		tenantID := helpers.GetString(entry, "id")

		payload, err := json.Marshal(map[string]any{
			"tenantId":     tenantID,
			"applications": []string{applicationID},
		})
		if err != nil {
			return err
		}

		var decodedResponse models.TenantEntitlementResponse
		if err := ms.HTTPClient.DeleteWithPayloadReturnStruct(requestURL, payload, headers, &decodedResponse); err != nil {
			return err
		}
		slog.Info(ms.Action.Name, "text", "Removed tenant entitlement", "tenant", tenantName, "flowId", decodedResponse.FlowID)
	}

	return nil
}
