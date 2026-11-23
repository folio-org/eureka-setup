package constant

import (
	"os"
	"time"
)

const (
	// Command wait durations
	DeployApplicationPartitionWait    = 15 * time.Second
	DeploySystemWait                  = 15 * time.Second
	DeployAdditionalSystemWait        = 15 * time.Second
	DeployManagementWait              = 5 * time.Second
	DeployModulesWait                 = 5 * time.Second
	ModuleReadinessWait               = 10 * time.Second
	KongReadinessWait                 = 10 * time.Second
	AttachCapabilitySetsPollWait      = 30 * time.Second
	AttachCapabilitySetsRebalanceWait = 30 * time.Second
	AttachCapabilitySetsTimeoutWait   = 30 * time.Second
	ConsortiumTenantStatusWait        = 10 * time.Second
	CreateTenantEntitlementWait       = 30 * time.Second
	EntitlementFlowPollWait           = 5 * time.Second

	// Readiness retries
	ModuleReadinessMaxRetries     = 70
	KongRouteReadinessMaxRetries  = 30
	ConsumerGroupRebalanceRetries = 70
	ConsumerGroupPollMaxRetries   = 70
	EntitlementFlowMaxFailedPolls = 3

	// Context timeout durations
	ContextTimeoutDockerList         = 30 * time.Second
	ContextTimeoutDockerImagePull    = 5 * time.Minute
	ContextTimeoutDockerDeploy       = 2 * time.Minute
	ContextTimeoutDockerUndeploy     = 1 * time.Minute
	ContextTimeoutVaultClient        = 30 * time.Second
	ContextTimeoutVaultContainerLogs = 30 * time.Second
	ContextTimeoutAWSConfig          = 30 * time.Second

	// HTTP client timeouts
	HTTPClientPingTimeout = 15 * time.Second
	HTTPClientTimeout     = 10 * time.Minute

	// Custom HTTP client transport settings
	HTTPClientDialTimeout           = 30 * time.Second
	HTTPClientKeepAlive             = 30 * time.Second
	HTTPClientMaxIdleConns          = 10
	HTTPClientMaxIdleConnsPerHost   = 2
	HTTPClientIdleConnTimeout       = 90 * time.Second
	HTTPClientResponseHeaderTimeout = 5 * time.Minute
	HTTPClientExpectContinueTimeout = 1 * time.Second

	// Ping HTTP client transport settings
	HTTPClientPingDialTimeout           = 5 * time.Second
	HTTPClientPingKeepAlive             = -1 // Disable TCP keep-alive
	HTTPClientPingDisableKeepAlives     = true
	HTTPClientPingMaxIdleConns          = 0
	HTTPClientPingMaxIdleConnsPerHost   = 0
	HTTPClientPingIdleConnTimeout       = 0
	HTTPClientPingResponseHeaderTimeout = 5 * time.Second

	// Docker log properties
	DockerLogHeaderSize = 8
	DockerLogSizeOffset = 4

	// Retry HTTP client properties
	RetryHTTPClientRetryMax     = 5
	RetryHTTPClientRetryWaitMin = 2 * time.Second
	RetryHTTPClientRetryWaitMax = 10 * time.Second

	SidecarProjectName = "folio-module-sidecar"

	// Folio source Git repository URLs
	PlatformLspRepositoryURL = "https://github.com/folio-org/platform-lsp.git"

	// Folio source Git repository labels
	PlatformLspLabel = "platform-lsp"

	// Folio source Git local repository output directories
	PlatformLspOutputDir = "platform-lsp"

	// Branch names
	StripesBranch = "snapshot"

	// Stripes config the UI build substitutes and builds
	StripesConfigFile = "stripes.config.js"

	// Module descriptor file name
	ModuleDescriptor = "ModuleDescriptor.json"

	// AWS ECR env var name
	ECRRepositoryEnv = "AWS_ECR_FOLIO_REPO"

	// Container resources
	ModuleCPU               = 1
	ModuleMemoryReservation = 120
	ModuleMemory            = 750
	ModuleSwap              = -1

	// Sidecar resources
	SidecarCPU               = 1
	SidecarMemoryReservation = 64
	SidecarMemory            = 450
	SidecarSwap              = -1

	// Charset for key generation
	Charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	// HTTP Headers
	ApplicationJSON           = "application/json"
	ApplicationFormURLEncoded = "application/x-www-form-urlencoded"
	ContentTypeHeader         = "Content-Type"
	AuthorizationHeader       = "Authorization"
	OkapiTenantHeader         = "X-Okapi-Tenant"
	OkapiTokenHeader          = "X-Okapi-Token"

	// Consortium properties
	NoneConsortium = "nop"

	// Configs
	ConfigPrefix = "config"
	ConfigDir    = ".eureka"
	ConfigType   = "yaml"

	// DirPerm is the mode for all directories created under the ~/.eureka config directory (owner-only)
	DirPerm os.FileMode = 0700

	// Logs
	LogDir             = "logs"
	LogTimestampFormat = "20060102-150405"

	// Module registries
	FolioRegistry  = "folio"
	EurekaRegistry = "eureka"

	// Files
	ModulesFile               = "modules.json"
	CapabilitySetsFilePattern = "%s_capability_sets.json"

	// Docker compose properties
	DockerComposeWorkDir = "./misc"

	// Container network properties
	NetworkID         = "eureka"
	NetworkAlias      = "eureka-net"
	DockerHostname    = "host.docker.internal"
	DockerGatewayIP   = "172.17.0.1"
	HostIP            = "0.0.0.0"
	PrivateServerPort = "8081"
	PrivateDebugPort  = "5005"

	// Container regexp patterns
	ManagementModulePattern               = "mgr-"
	EdgeModulePattern                     = "edge-"
	AllContainerPattern                   = "^eureka-"
	ProfileContainerPattern               = "^eureka-%s"
	ManagementContainerPattern            = "^eureka-mgr-"
	ModuleContainerPattern                = "^eureka-%s-[a-z]+-[a-z]+(-[a-z]{3,})?$"
	SidecarContainerPattern               = "^eureka-%s-[a-z]+-[a-z]+(-[a-z]{3,})?-sc$"
	SingleModuleOrSidecarContainerPattern = "^(eureka-%s-)(%[2]s|%[2]s-sc)$"
	SingleUiContainerPattern              = "eureka-platform-lsp-ui-%s"

	// Other regexp patterns
	VaultRootTokenPattern = "init.sh: Root VAULT TOKEN is:"
	ColonDelimitedPattern = ".*:"
	ModuleIDPattern       = `^([a-z_-]+)([\d_.-]+)([-\w.]+)$`
	NewLinePattern        = `[\r\n\s-]+`
	ProtocolPattern       = `^[a-zA-Z]+://`

	// System containers name
	DozzleContainer        = "dozzle"
	PostgreSQLContainer    = "postgres"
	KafkaContainer         = "kafka"
	KafkaToolsContainer    = "kafka-tools"
	KeycloakProxyContainer = "keycloak"
	KeycloakContainer      = "keycloak-internal"
	KongContainer          = "kong"
	VaultContainer         = "vault"
	OpenSearchContainer    = "opensearch"
	GarageContainer        = "garage"
	FTPServerContainer     = "ftp-server"

	// Keycloak properties
	KeycloakAdminClient                    = "admin-cli"
	KeycloakAdminUsername                  = "admin"
	KeycloakAdminPassword                  = "admin"
	KeycloakMasterRealm                    = "master"
	KeycloakMasterRealmAccessTokenLifespan = 3600
	KeycloakTenantRealmAccessTokenLifespan = 3600

	// System container ports
	KongPort        = "8000"
	KongAdminPort   = "8001"
	VaultServerPort = "8200"

	// System container internal endpoints
	KafkaTCP     = "kafka.eureka:9092"
	VaultHTTP    = "http://vault.eureka:8200"
	KeycloakHTTP = "http://keycloak.eureka:8080"

	// System container external endpoints
	KongExternalHTTP     = "http://localhost:8000"
	KeycloakExternalHTTP = "http://keycloak.eureka:8080"

	// Default UI URL, set as the platformLspURL flag default and overridable per tenant via platform-lsp-url in the config
	DefaultPlatformLspURL = "http://localhost:3000"

	// Backend modules
	ModSearchModule           = "mod-search"
	ModDataExportWorkerModule = "mod-data-export-worker"

	// Kafka consumer group properties
	ConsumerGroupSuffix  = "mod-roles-keycloak-capability-group"
	ConsumerGroupPattern = `^%s(-.*)?$`
	ErrNoActiveMembers   = "has no active members."
	ErrRebalancing       = "is rebalancing."
	ErrTimeoutException  = "TimeoutException"
)

// ==================== Entitlement Flow Statuses ====================

const (
	FlowQueued             = "queued"
	FlowInProgress         = "in_progress"
	FlowCancelled          = "cancelled"
	FlowCancellationFailed = "cancellation_failed"
	FlowFailed             = "failed"
	FlowFinished           = "finished"
)

// ==================== Container Types ====================

const (
	Management = "management"
	Module     = "module"
	Sidecar    = "sidecar"
)

func GetContainerTypes() []string {
	return []string{Module, Sidecar, Management}
}

// ==================== Tenant Types ====================

type TenantType string

const (
	All     = ""
	Default = "default"
	Central = "central"
	Member  = "member"
)

func GetTenantTypes() []TenantType {
	return []TenantType{Central, Member}
}

// ==================== Keycloak Grant Types ====================

type KeycloakGrantType string

const (
	ClientCredentials = "client_credentials"
	Password          = "password"
)

// ==================== Token Types ====================

const (
	DefaultToken        string = "tenant"
	MasterCustomToken   string = "master-custom"
	MasterAdminCLIToken string = "master-admin-cli"
)

func GetTokenTypes() []string {
	return []string{DefaultToken, MasterCustomToken, MasterAdminCLIToken}
}

// ==================== Docker Hub & local namespaces ====================

const (
	SnapshotNamespace = "folioci"
	ReleaseNamespace  = "folioorg"
	LocalNamespace    = "foliolocal"

	// DeprecatedUINamespace is the former default for namespaces.platform-lsp-ui, no longer maintained (see issue #225)
	DeprecatedUINamespace = "bkadirkhodjaev"
)

func GetNamespaces() []string {
	return []string{SnapshotNamespace, ReleaseNamespace, LocalNamespace}
}

// ==================== Required Containers ====================

func GetInitialRequiredContainers() []string {
	return []string{
		DozzleContainer,
		PostgreSQLContainer,
		KafkaContainer,
		KafkaToolsContainer,
		VaultContainer,
		KeycloakProxyContainer,
		KeycloakContainer,
		KongContainer,
	}
}

// ==================== Profiles ====================

const (
	CombinedProfile           = "combined"
	CombinedNativeProfile     = "combined-native"
	CombinedNativeOtelProfile = "combined-native-otel"
	ExportProfile             = "export"
	SearchProfile             = "search"
	EdgeProfile               = "edge"
	ERMProfile                = "erm"
	ECSProfile                = "ecs"
	ECSSingleProfile          = "ecs-single"
	ECSMigrationProfile       = "ecs-migration"
	ImportProfile             = "import"
)

func GetProfiles() []string {
	return []string{
		CombinedProfile,
		CombinedNativeProfile,
		CombinedNativeOtelProfile,
		ExportProfile,
		SearchProfile,
		EdgeProfile,
		ERMProfile,
		ECSProfile,
		ECSSingleProfile,
		ECSMigrationProfile,
		ImportProfile,
	}
}

func GetDefaultProfile() string {
	return CombinedProfile
}
