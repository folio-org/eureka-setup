package managementsvc_test

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/folio-org/eureka-setup/eureka-cli/constant"
	apperrors "github.com/folio-org/eureka-setup/eureka-cli/errors"
	"github.com/folio-org/eureka-setup/eureka-cli/internal/testhelpers"
	"github.com/folio-org/eureka-setup/eureka-cli/managementsvc"
	"github.com/folio-org/eureka-setup/eureka-cli/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

const flowTestApplicationID = "app-1.0.1"

type entitlementOperation struct {
	name          string
	requestMethod string
	call          func(svc *managementsvc.ManagementSvc) error
}

var entitlementOperations = []entitlementOperation{
	{
		name:          "create",
		requestMethod: "PostReturnStruct",
		call: func(svc *managementsvc.ManagementSvc) error {
			return svc.CreateTenantEntitlementForApplication("test-consortium", constant.Member, flowTestApplicationID)
		},
	},
	{
		name:          "upgrade",
		requestMethod: "PutReturnStruct",
		call: func(svc *managementsvc.ManagementSvc) error {
			return svc.UpgradeTenantEntitlement("test-consortium", constant.Member, flowTestApplicationID)
		},
	},
}

type flowPoll struct {
	body string
	err  error
}

// flowTest wires a ManagementSvc to a mocked gateway and records the entitlement requests and flow polls in order,
// in timeline with the time elapsed since newFlowTest. Run it inside a synctest bubble, whose fake clock lets the
// waits pass at once.
type flowTest struct {
	svc      *managementsvc.ManagementSvc
	mockHTTP *testhelpers.MockHTTPClient
	start    time.Time
	events   []string
	timeline []string
}

func newFlowTest(configTenants []string, tenants ...models.Tenant) *flowTest {
	mockHTTP := &testhelpers.MockHTTPClient{}
	action := testhelpers.NewMockAction()
	action.KeycloakMasterAccessToken = "test-token"
	action.ConfigTenants = map[string]any{}
	for _, name := range configTenants {
		action.ConfigTenants[name] = map[string]any{}
	}
	mockTenantSvc := &MockTenantSvc{}
	mockTenantSvc.On("GetEntitlementTenantParameters", "test-consortium").Return("params", nil)

	svc := managementsvc.New(action, mockHTTP, mockTenantSvc)
	ft := &flowTest{svc: svc, mockHTTP: mockHTTP, start: time.Now()}

	mockHTTP.On("GetRetryReturnStruct",
		mock.MatchedBy(func(url string) bool { return strings.Contains(url, "/tenants?") }),
		mock.Anything,
		mock.Anything).
		Run(func(args mock.Arguments) {
			args.Get(2).(*models.TenantsResponse).Tenants = tenants
		}).
		Return(nil)

	return ft
}

func (ft *flowTest) record(event string) {
	ft.events = append(ft.events, event)
	ft.timeline = append(ft.timeline, time.Since(ft.start).String()+" "+event)
}

// onEntitlementLookup answers the lookup of a tenant's entitlements, which only the create operation makes
func (ft *flowTest) onEntitlementLookup(tenantName string, entitledApplicationID string, err error) {
	ft.mockHTTP.On("GetRetryReturnStruct",
		mock.MatchedBy(func(url string) bool { return strings.Contains(url, "/entitlements?tenant="+tenantName+"&") }),
		mock.Anything,
		mock.Anything).
		Run(func(args mock.Arguments) {
			if entitledApplicationID != "" {
				args.Get(2).(*models.TenantEntitlementResponse).Entitlements = []models.TenantEntitlementDTO{
					{ApplicationID: entitledApplicationID},
				}
			}
		}).
		Return(err).
		Maybe()
}

func (ft *flowTest) onRequest(requestMethod, tenantID, flowID string, err error) {
	ft.mockHTTP.On(requestMethod,
		mock.MatchedBy(func(url string) bool { return strings.Contains(url, "/entitlements?") }),
		mock.MatchedBy(func(payload []byte) bool {
			var request models.TenantEntitlementRequest
			return json.Unmarshal(payload, &request) == nil && request.TenantID == tenantID &&
				len(request.Applications) == 1 && request.Applications[0] == flowTestApplicationID
		}),
		mock.Anything,
		mock.Anything).
		Run(func(args mock.Arguments) {
			ft.record("request:" + tenantID)
			if err == nil {
				args.Get(3).(*models.TenantEntitlementResponse).FlowID = flowID
			}
		}).
		Return(err).
		Once()
}

func (ft *flowTest) onPolls(flowID string, polls ...flowPoll) {
	for _, poll := range polls {
		var body any
		if poll.err == nil {
			body = []byte(poll.body)
		}
		ft.mockHTTP.On("GetReturnRawBytes",
			mock.MatchedBy(func(url string) bool {
				return strings.HasSuffix(url, "/entitlement-flows/"+flowID+"?includeStages=true")
			}),
			mock.MatchedBy(func(headers map[string]string) bool {
				return headers[constant.OkapiTokenHeader] == "test-token"
			})).
			Run(func(mock.Arguments) {
				ft.record("poll:" + flowID)
			}).
			Return(body, poll.err).
			Once()
	}
}

func TestTenantEntitlement_FlowWait(t *testing.T) {
	pollErr := errors.New("gateway unreachable")
	failedFlow := `{"id": "flow-1", "status": "failed", "stages": [
			{"name": "FlowInitializer", "status": "finished"},
			{"name": "FlowFinalizer", "status": "failed", "errorType": "FlowError", "errorMessage": "flow stopped"}
		], "applicationFlows": [{"applicationId": "app-1.0.1", "status": "failed", "stages": [
			{"name": "mod-a-1.0.0-FolioModuleInstaller", "status": "finished", "errorType": null, "errorMessage": null},
			{"name": "mod-a-1.0.0-CapabilitiesEventPublisher", "status": "failed", "errorType": "ServiceException", "errorMessage": "capability rejected"},
			{"name": "mod-b-2.0.0-SystemUserEventPublisher", "status": "failed"},
			{"name": "mod-c-3.0.0-ScheduledJobEventPublisher", "status": "cancelled"}
		]}]}`

	tests := []struct {
		name          string
		flowID        string
		polls         []flowPoll
		wantErrIs     error
		wantErrParts  []string
		wantErrAbsent []string
	}{
		{
			name:   "finished after three polls",
			flowID: "flow-1",
			polls:  []flowPoll{{body: `{"status": "queued"}`}, {body: `{"status": "in_progress"}`}, {body: `{"status": "finished"}`}},
		},
		{
			name:      "failed with stage details",
			flowID:    "flow-1",
			polls:     []flowPoll{{body: `{"status": "in_progress"}`}, {body: failedFlow}},
			wantErrIs: apperrors.ErrDeploymentFailed,
			wantErrParts: []string{
				"entitlement flow flow-1 of tenant tenant-1 ended with status failed",
				"FlowFinalizer (failed): FlowError: flow stopped",
				"mod-a-1.0.0-CapabilitiesEventPublisher (failed): ServiceException: capability rejected",
				"mod-b-2.0.0-SystemUserEventPublisher (failed): no error type or message",
				"ASYNC_CONFIRMATION_TIMEOUT",
				"undeploy and redeploy the application",
			},
			wantErrAbsent: []string{"FlowInitializer", "FolioModuleInstaller", "ScheduledJobEventPublisher"},
		},
		{
			name:         "cancelled",
			flowID:       "flow-1",
			polls:        []flowPoll{{body: `{"status": "cancelled"}`}},
			wantErrIs:    apperrors.ErrDeploymentFailed,
			wantErrParts: []string{"ended with status cancelled", "the flow reports no failed stage"},
		},
		{
			name:         "cancellation failed",
			flowID:       "flow-1",
			polls:        []flowPoll{{body: `{"status": "cancellation_failed"}`}},
			wantErrIs:    apperrors.ErrDeploymentFailed,
			wantErrParts: []string{"ended with status cancellation_failed"},
		},
		{
			name:         "unknown status",
			flowID:       "flow-1",
			polls:        []flowPoll{{body: `{"status": "paused"}`}},
			wantErrParts: []string{`entitlement flow flow-1 has the unknown status "paused"`},
		},
		{
			name:         "response without status",
			flowID:       "flow-1",
			polls:        []flowPoll{{body: `{}`}},
			wantErrParts: []string{`entitlement flow flow-1 has the unknown status ""`},
		},
		{
			name:         "empty response",
			flowID:       "flow-1",
			polls:        []flowPoll{{body: ``}},
			wantErrParts: []string{"status response of entitlement flow flow-1 cannot be read"},
		},
		{
			name:         "missing flow id",
			flowID:       "",
			wantErrIs:    apperrors.ErrNotFound,
			wantErrParts: []string{"flow id in the entitlement response of tenant tenant-1"},
		},
		{
			name:         "three failed polls in a row",
			flowID:       "flow-1",
			polls:        []flowPoll{{body: `{"status": "in_progress"}`}, {err: pollErr}, {err: pollErr}, {err: pollErr}},
			wantErrIs:    pollErr,
			wantErrParts: []string{"status request of entitlement flow flow-1 failed 3 times in a row"},
		},
		{
			name:   "failed polls interrupted by a successful one",
			flowID: "flow-1",
			polls: []flowPoll{
				{err: pollErr}, {err: pollErr}, {body: `{"status": "in_progress"}`},
				{err: pollErr}, {err: pollErr}, {body: `{"status": "finished"}`},
			},
		},
	}
	for _, operation := range entitlementOperations {
		for _, tt := range tests {
			t.Run(operation.name+"/"+tt.name, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					// Arrange
					ft := newFlowTest([]string{"tenant-1"}, models.Tenant{ID: "id-1", Name: "tenant-1"})
					ft.onEntitlementLookup("tenant-1", "", nil)
					ft.onRequest(operation.requestMethod, "id-1", tt.flowID, nil)
					ft.onPolls("flow-1", tt.polls...)

					// Act
					err := operation.call(ft.svc)

					// Assert
					if tt.wantErrIs == nil && len(tt.wantErrParts) == 0 {
						assert.NoError(t, err)
					} else {
						assert.True(t, apperrors.IsEntitlementApplied(err))
						if tt.wantErrIs != nil {
							assert.ErrorIs(t, err, tt.wantErrIs)
						}
						for _, part := range tt.wantErrParts {
							assert.Contains(t, err.Error(), part)
						}
						for _, absent := range tt.wantErrAbsent {
							assert.NotContains(t, err.Error(), absent)
						}
					}
					ft.mockHTTP.AssertNumberOfCalls(t, "GetReturnRawBytes", len(tt.polls))
					ft.mockHTTP.AssertExpectations(t)
				})
			})
		}
	}
}

func TestTenantEntitlement_FlowWaitAcrossTenants(t *testing.T) {
	requestErr := errors.New("request rejected")
	pollErr := errors.New("gateway unreachable")
	bodyErr := errors.New("unexpected EOF")
	tenants := []models.Tenant{{ID: "id-1", Name: "tenant-1"}, {ID: "id-2", Name: "tenant-2"}}
	finished := flowPoll{body: `{"status": "finished"}`}
	inProgress := flowPoll{body: `{"status": "in_progress"}`}

	tests := []struct {
		name          string
		operations    []string
		configTenants []string
		arrange       func(ft *flowTest, requestMethod string)
		wantEvents    []string
		wantErrIs     error
		wantApplied   bool
	}{
		{
			name:          "second request follows the first finished flow",
			configTenants: []string{"tenant-1", "tenant-2"},
			arrange: func(ft *flowTest, requestMethod string) {
				ft.onRequest(requestMethod, "id-1", "flow-1", nil)
				ft.onPolls("flow-1", inProgress, inProgress, finished)
				ft.onRequest(requestMethod, "id-2", "flow-2", nil)
				ft.onPolls("flow-2", finished)
			},
			wantEvents: []string{"request:id-1", "poll:flow-1", "poll:flow-1", "poll:flow-1", "request:id-2", "poll:flow-2"},
		},
		{
			name:          "tenant outside the profile is skipped",
			configTenants: []string{"tenant-2"},
			arrange: func(ft *flowTest, requestMethod string) {
				ft.onRequest(requestMethod, "id-2", "flow-2", nil)
				ft.onPolls("flow-2", finished)
			},
			wantEvents: []string{"request:id-2", "poll:flow-2"},
		},
		{
			name:          "entitled tenant is skipped",
			operations:    []string{"create"},
			configTenants: []string{"tenant-1", "tenant-2"},
			arrange: func(ft *flowTest, requestMethod string) {
				ft.onEntitlementLookup("tenant-1", flowTestApplicationID, nil)
				ft.onRequest(requestMethod, "id-2", "flow-2", nil)
				ft.onPolls("flow-2", finished)
			},
			wantEvents: []string{"request:id-2", "poll:flow-2"},
		},
		{
			name:          "failed first request is not an applied entitlement",
			configTenants: []string{"tenant-1", "tenant-2"},
			arrange: func(ft *flowTest, requestMethod string) {
				ft.onRequest(requestMethod, "id-1", "", requestErr)
			},
			wantEvents: []string{"request:id-1"},
			wantErrIs:  requestErr,
		},
		{
			name:          "unreadable response of the first request is an applied entitlement",
			configTenants: []string{"tenant-1", "tenant-2"},
			arrange: func(ft *flowTest, requestMethod string) {
				ft.onRequest(requestMethod, "id-1", "", apperrors.ResponseBodyInvalid(bodyErr))
			},
			wantEvents:  []string{"request:id-1"},
			wantErrIs:   bodyErr,
			wantApplied: true,
		},
		{
			name:          "failed first flow stops before the second request",
			configTenants: []string{"tenant-1", "tenant-2"},
			arrange: func(ft *flowTest, requestMethod string) {
				ft.onRequest(requestMethod, "id-1", "flow-1", nil)
				ft.onPolls("flow-1", flowPoll{body: `{"status": "failed"}`})
			},
			wantEvents:  []string{"request:id-1", "poll:flow-1"},
			wantErrIs:   apperrors.ErrDeploymentFailed,
			wantApplied: true,
		},
		{
			name:          "failed polls after an accepted request",
			configTenants: []string{"tenant-1", "tenant-2"},
			arrange: func(ft *flowTest, requestMethod string) {
				ft.onRequest(requestMethod, "id-1", "flow-1", nil)
				ft.onPolls("flow-1", flowPoll{err: pollErr}, flowPoll{err: pollErr}, flowPoll{err: pollErr})
			},
			wantEvents:  []string{"request:id-1", "poll:flow-1", "poll:flow-1", "poll:flow-1"},
			wantErrIs:   pollErr,
			wantApplied: true,
		},
		{
			name:          "failed request of a later tenant",
			configTenants: []string{"tenant-1", "tenant-2"},
			arrange: func(ft *flowTest, requestMethod string) {
				ft.onRequest(requestMethod, "id-1", "flow-1", nil)
				ft.onPolls("flow-1", finished)
				ft.onRequest(requestMethod, "id-2", "", requestErr)
			},
			wantEvents:  []string{"request:id-1", "poll:flow-1", "request:id-2"},
			wantErrIs:   requestErr,
			wantApplied: true,
		},
		{
			name:          "failed entitlement lookup of a later tenant",
			operations:    []string{"create"},
			configTenants: []string{"tenant-1", "tenant-2"},
			arrange: func(ft *flowTest, requestMethod string) {
				ft.onRequest(requestMethod, "id-1", "flow-1", nil)
				ft.onPolls("flow-1", finished)
				ft.onEntitlementLookup("tenant-2", "", requestErr)
			},
			wantEvents:  []string{"request:id-1", "poll:flow-1"},
			wantErrIs:   requestErr,
			wantApplied: true,
		},
	}
	for _, operation := range entitlementOperations {
		for _, tt := range tests {
			if len(tt.operations) > 0 && !slices.Contains(tt.operations, operation.name) {
				continue
			}
			t.Run(operation.name+"/"+tt.name, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					// Arrange
					ft := newFlowTest(tt.configTenants, tenants...)
					tt.arrange(ft, operation.requestMethod)
					ft.onEntitlementLookup("tenant-1", "", nil)
					ft.onEntitlementLookup("tenant-2", "", nil)

					// Act
					err := operation.call(ft.svc)

					// Assert
					if tt.wantErrIs == nil {
						assert.NoError(t, err)
					} else {
						assert.ErrorIs(t, err, tt.wantErrIs)
					}
					assert.Equal(t, tt.wantApplied, apperrors.IsEntitlementApplied(err))
					assert.Equal(t, tt.wantEvents, ft.events)
					ft.mockHTTP.AssertExpectations(t)
				})
			})
		}
	}
}

func TestTenantEntitlement_WaitTimeline(t *testing.T) {
	tenants := []models.Tenant{{ID: "id-1", Name: "tenant-1"}, {ID: "id-2", Name: "tenant-2"}}
	tests := []struct {
		name         string
		arrange      func(ft *flowTest, requestMethod string)
		wantTimeline map[string][]string
		wantEnd      map[string]time.Duration
	}{
		{
			name: "finished flows",
			arrange: func(ft *flowTest, requestMethod string) {
				ft.onRequest(requestMethod, "id-1", "flow-1", nil)
				ft.onPolls("flow-1", flowPoll{body: `{"status": "in_progress"}`}, flowPoll{body: `{"status": "finished"}`})
				ft.onRequest(requestMethod, "id-2", "flow-2", nil)
				ft.onPolls("flow-2", flowPoll{body: `{"status": "finished"}`})
			},
			wantTimeline: map[string][]string{
				"create":  {"0s request:id-1", "0s poll:flow-1", "5s poll:flow-1", "35s request:id-2", "35s poll:flow-2"},
				"upgrade": {"0s request:id-1", "0s poll:flow-1", "5s poll:flow-1", "5s request:id-2", "5s poll:flow-2"},
			},
			wantEnd: map[string]time.Duration{"create": 65 * time.Second, "upgrade": 5 * time.Second},
		},
		{
			name: "failed flow",
			arrange: func(ft *flowTest, requestMethod string) {
				ft.onRequest(requestMethod, "id-1", "flow-1", nil)
				ft.onPolls("flow-1", flowPoll{body: `{"status": "failed"}`})
			},
			wantTimeline: map[string][]string{
				"create":  {"0s request:id-1", "0s poll:flow-1"},
				"upgrade": {"0s request:id-1", "0s poll:flow-1"},
			},
			wantEnd: map[string]time.Duration{"create": 0, "upgrade": 0},
		},
	}
	for _, operation := range entitlementOperations {
		for _, tt := range tests {
			t.Run(operation.name+"/"+tt.name, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					// Arrange
					ft := newFlowTest([]string{"tenant-1", "tenant-2"}, tenants...)
					tt.arrange(ft, operation.requestMethod)
					ft.onEntitlementLookup("tenant-1", "", nil)
					ft.onEntitlementLookup("tenant-2", "", nil)

					// Act
					_ = operation.call(ft.svc)

					// Assert
					assert.Equal(t, tt.wantTimeline[operation.name], ft.timeline)
					assert.Equal(t, tt.wantEnd[operation.name], time.Since(ft.start))
					ft.mockHTTP.AssertExpectations(t)
				})
			})
		}
	}
}
