package models

// ==================== Tenant Management ====================

// TenantCreateRequest represents the payload for creating a new tenant
type TenantCreateRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// TenantsResponse represents the response containing a list of tenants
type TenantsResponse struct {
	Tenants []Tenant `json:"tenants"`
}

// Tenant represents a tenant entity in the management system
type Tenant struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// ==================== Tenant Entitlement Management ====================

// TenantEntitlementRequest represents the payload for creating or removing tenant entitlements
type TenantEntitlementRequest struct {
	TenantID     string   `json:"tenantId"`
	Applications []string `json:"applications"`
}

// TenantEntitlementResponse represents the response from creating/removing tenant entitlements
type TenantEntitlementResponse struct {
	TotalRecords int                    `json:"totalRecords"`
	FlowID       string                 `json:"flowId"`
	Entitlements []TenantEntitlementDTO `json:"entitlements"`
}

// TenantEntitlementDTO represents a single tenant entitlement
type TenantEntitlementDTO struct {
	ApplicationID string `json:"applicationId"`
	TenantID      string `json:"tenantId"`
}

// EntitlementFlow represents the response of an entitlement flow request with its stages included
type EntitlementFlow struct {
	ID               string                       `json:"id"`
	Status           string                       `json:"status"`
	Stages           []EntitlementFlowStage       `json:"stages"`
	ApplicationFlows []EntitlementApplicationFlow `json:"applicationFlows"`
}

// EntitlementApplicationFlow represents the part of an entitlement flow that handles one application
type EntitlementApplicationFlow struct {
	ApplicationID string                 `json:"applicationId"`
	Status        string                 `json:"status"`
	Stages        []EntitlementFlowStage `json:"stages"`
}

// EntitlementFlowStage represents a stage of an entitlement flow; a module stage is named <moduleId>-<stage>
type EntitlementFlowStage struct {
	Name         string `json:"name"`
	Status       string `json:"status"`
	ErrorType    string `json:"errorType"`
	ErrorMessage string `json:"errorMessage"`
}

// ==================== Application Management ====================

// ApplicationDescriptorSource is an Eureka application descriptor read from application.descriptor (file or URL).
// It supplies the module inventory of a profile; dependencies are intentionally not read because
// application.dependencies in the profile names the applications available in the local installation.
type ApplicationDescriptorSource struct {
	ID                  string              `json:"id"`
	Name                string              `json:"name"`
	Version             string              `json:"version"`
	Modules             []ApplicationModule `json:"modules"`
	UIModules           []ApplicationModule `json:"uiModules"`
	ModuleDescriptors   []map[string]any    `json:"moduleDescriptors"`
	UIModuleDescriptors []map[string]any    `json:"uiModuleDescriptors"`
}

// ApplicationModule represents a module within an application
type ApplicationModule struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
	URL     string `json:"url,omitempty"`
}

// ApplicationDescriptor represents an application descriptor response from the API
type ApplicationDescriptor struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Version     string         `json:"version"`
	Description string         `json:"description,omitempty"`
	Platform    string         `json:"platform,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
}

// ApplicationsResponse represents the response containing a list of application descriptors
type ApplicationsResponse struct {
	ApplicationDescriptors []map[string]any `json:"applicationDescriptors"`
	TotalRecords           int              `json:"totalRecords"`
}

// ApplicationUpgradeRequest represents the payload necessary for the upgrading of the running application
type ApplicationUpgradeRequest struct {
	ApplicationName              string
	NewApplicationID             string
	NewApplicationVersion        string
	NewDependencies              any
	NewBackendModules            []map[string]any
	NewFrontendModules           []map[string]any
	NewBackendModuleDescriptors  []any
	NewFrontendModuleDescriptors []any
	ShouldBuild                  bool
}

// ModuleDiscoveryRequest represents the payload for registering module discovery information
type ModuleDiscoveryRequest struct {
	Discovery []ModuleDiscovery `json:"discovery"`
}

// ModuleDiscoveryResponse represents the response containing a list of module discovery information
type ModuleDiscoveryResponse struct {
	Discovery    []ModuleDiscovery `json:"discovery"`
	TotalRecords int               `json:"totalRecords"`
}

// ModuleDiscovery represents discovery information for a deployed module
type ModuleDiscovery struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Version  string `json:"version"`
	Location string `json:"location"`
}

// ==================== LSP Platform Descriptor ====================

// PlatformDescriptor represents the LSP platform descriptor JSON payload
type PlatformDescriptor struct {
	Name             string                `json:"name"`
	Version          string                `json:"version"`
	Description      string                `json:"description"`
	EurekaComponents []PlatformApplication `json:"eureka-components"`
	Applications     PlatformApplications  `json:"applications"`
}

// PlatformApplications contains the required, optional and experimental application lists from the platform descriptor
type PlatformApplications struct {
	Required     []PlatformApplication `json:"required"`
	Optional     []PlatformApplication `json:"optional"`
	Experimental []PlatformApplication `json:"experimental"`
}

// PlatformApplication represents a named and versioned application entry in the platform descriptor
type PlatformApplication struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}
