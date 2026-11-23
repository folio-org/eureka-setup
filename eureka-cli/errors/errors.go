package errors

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// FlagReader interface allows us to accept flag structs without importing the flags package
type FlagReader interface {
	GetName() string
}

// ==================== Base Errors ====================

var (
	ErrNotFound         = errors.New("resource not found")
	ErrInvalidInput     = errors.New("invalid input")
	ErrTimeout          = errors.New("operation timed out")
	ErrNotReady         = errors.New("resource not ready")
	ErrUnauthorized     = errors.New("unauthorized")
	ErrConfigMissing    = errors.New("configuration missing")
	ErrDeploymentFailed = errors.New("deployment failed")
	ErrAccessTokenBlank = errors.New("access token cannot be blank")
	ErrTenantNameBlank  = errors.New("tenant name cannot be blank")
)

// ==================== Generic Error Helpers ====================

func Wrap(err error, message string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", message, err)
}

func Wrapf(err error, format string, args ...any) error {
	if err == nil {
		return nil
	}
	message := fmt.Sprintf(format, args...)
	return fmt.Errorf("%s: %w", message, err)
}

func New(message string) error {
	return errors.New(message)
}

func Newf(format string, args ...any) error {
	return fmt.Errorf(format, args...)
}

// ==================== Validation Errors ====================

func ActionNil() error {
	return errors.New("action cannot be nil")
}

func LoggerNil() error {
	return errors.New("logger cannot be nil")
}

func RequiredParameterMissing(param string) error {
	return fmt.Errorf("%w: %s parameter required", ErrInvalidInput, param)
}

func AccessTokenBlank() error {
	return ErrAccessTokenBlank
}

func TenantNameBlank() error {
	return ErrTenantNameBlank
}

// ==================== HTTP Errors ====================

// HTTPError represents an HTTP request error with status code
type HTTPError struct {
	StatusCode int
	Method     string
	URL        string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("request failed with status %d for URL: %s %s", e.StatusCode, e.Method, e.URL)
}

// Is allows errors.Is to match HTTPError instances with the same status code
func (e *HTTPError) Is(target error) bool {
	if t, ok := target.(*HTTPError); ok {
		return e.StatusCode == t.StatusCode
	}
	return false
}

var (
	ErrHTTP404NotFound = &HTTPError{StatusCode: http.StatusNotFound}
)

func PingFailed(url string, err error) error {
	return fmt.Errorf("failed to ping %s: %w", url, err)
}

func PingFailedWithStatus(url string, statusCode int) error {
	return fmt.Errorf("failed to ping %s: received status code %d (%s)", url, statusCode, http.StatusText(statusCode))
}

func PingNilResponse(url string) error {
	return fmt.Errorf("received nil response from %s", url)
}

func RequestFailed(statusCode int, method, url string) error {
	return &HTTPError{
		StatusCode: statusCode,
		Method:     method,
		URL:        url,
	}
}

// ResponseBodyError wraps a failure to read or decode the body of a successful response
type ResponseBodyError struct {
	Err error
}

func (e *ResponseBodyError) Error() string {
	return fmt.Sprintf("response body cannot be read: %v", e.Err)
}

func (e *ResponseBodyError) Unwrap() error {
	return e.Err
}

func ResponseBodyInvalid(err error) error {
	if err == nil {
		return nil
	}
	return &ResponseBodyError{Err: err}
}

func IsResponseBodyInvalid(err error) bool {
	var bodyErr *ResponseBodyError
	return errors.As(err, &bodyErr)
}

// ==================== Action Errors ====================

func UnsupportedPlatform(platform, address string) error {
	return fmt.Errorf("unsupported %s platform for %s", platform, address)
}

func GatewayURLConstructFailed(platform string, err error) error {
	return fmt.Errorf("failed to construct a gateway url for %s platform: %w", platform, err)
}

func NoFreeTCPPort(portStart, portEnd int) error {
	return fmt.Errorf("failed to find free TCP ports in range: %d-%d", portStart, portEnd)
}

func InvalidContainerPort(port int, err error) error {
	return fmt.Errorf("invalid container port %d: %w", port, err)
}

func HostnameNotReachable(hostname string, err error) error {
	return fmt.Errorf("%w: check if hostname exists in /etc/hosts: %s", err, hostname)
}

// ==================== AWS Errors ====================

func AWSConfigLoadFailed(err error) error {
	return fmt.Errorf("failed to load AWS config: %w", err)
}

func ECRAuthFailed(err error) error {
	return fmt.Errorf("%w: failed to get ECR authorization token: %w", ErrUnauthorized, err)
}

func ECRNoAuthData() error {
	return fmt.Errorf("%w: no authorization data from ECR", ErrUnauthorized)
}

func ECRTokenNil() error {
	return fmt.Errorf("%w: ECR authorization token is nil", ErrUnauthorized)
}

func ECRTokenDecodeFailed(err error) error {
	return fmt.Errorf("%w: failed to decode ECR authorization token: %w", ErrUnauthorized, err)
}

func ECRInvalidTokenFormat() error {
	return fmt.Errorf("%w: invalid ECR authorization token format", ErrUnauthorized)
}

// ==================== Consortium Errors ====================

func ConsortiumMissingCentralTenant(consortiumName string) error {
	return fmt.Errorf("%w: consortium %s does not contain a central tenant", ErrConfigMissing, consortiumName)
}

// ==================== File Errors ====================

func NotRegularFile(fileName string) error {
	return fmt.Errorf("%w: %s is not a regular file", ErrInvalidInput, fileName)
}

// ==================== Git Errors ====================

func CloneFailed(repoLabel string, err error) error {
	return fmt.Errorf("failed to clone repository %s: %w", repoLabel, err)
}

func FetchFailed(repoLabel string, err error) error {
	return fmt.Errorf("failed to fetch repository %s: %w", repoLabel, err)
}

func RemoteBranchMissing(repoLabel string, branch string, err error) error {
	return fmt.Errorf("%w: branch %s of repository %s is not available from origin: %w", ErrInvalidInput, branch, repoLabel, err)
}

func CheckoutOriginMismatch(repoLabel string, dir string, configuredURL string, originURL string) error {
	return fmt.Errorf("%w: checkout of %s at %s was cloned from %q, not from the configured %q; pass -u to replace the checkout or remove the directory", ErrInvalidInput, repoLabel, dir, originURL, configuredURL)
}

// ==================== Kafka Errors ====================

func KafkaNotReady(err error) error {
	return fmt.Errorf("%w: kafka not ready: %w", ErrNotReady, err)
}

func KafkaBrokerAPIFailed() error {
	return fmt.Errorf("%w: no output from Kafka broker API", ErrNotReady)
}

func ConsumerGroupRebalanceTimeout(consumerGroup string, err error) error {
	return fmt.Errorf("%w: consumer group %s rebalance exceeded: %w", ErrTimeout, consumerGroup, err)
}

func ConsumerGroupPollTimeout(consumerGroup string, maxRetries int) error {
	return fmt.Errorf("%w: consumer group %s polling exceeded maximum retries (%d)", ErrTimeout, consumerGroup, maxRetries)
}

func ContainerCommandFailed(stderr string) error {
	return fmt.Errorf("failed to execute container command, stderr: %s", stderr)
}

// ==================== Keycloak Errors ====================

func AccessTokenNotFound(requestURL string) error {
	return fmt.Errorf("%w: access token from response: %s", ErrNotFound, requestURL)
}

func ClientNotFound(clientID string) error {
	return fmt.Errorf("%w: expected exactly 1 client with id %s", ErrNotFound, clientID)
}

func RoleNotFound(roleName string) error {
	return fmt.Errorf("%w: expected exactly 1 role with name %s", ErrNotFound, roleName)
}

func UserNotFound(username, tenantName string) error {
	return fmt.Errorf("%w: user %s in tenant %s", ErrNotFound, username, tenantName)
}

// ==================== Kong Errors ====================

func KongRoutesNotReady(expected int) error {
	return fmt.Errorf("%w: kong routes %d", ErrNotReady, expected)
}

func KongAdminAPIFailed(statusCode int, status string) error {
	return fmt.Errorf("kong admin API failed: %d %s", statusCode, status)
}

// ==================== Application Errors ====================

func ApplicationNotFound(applicationName string) error {
	return fmt.Errorf("%w: failed to find the latest application for %s profile", ErrNotFound, applicationName)
}

func ParentApplicationNotFound(missing []string) error {
	return fmt.Errorf("%w: parent application(s) not registered in mgr-applications: %s", ErrDeploymentFailed, strings.Join(missing, ", "))
}

func ParentApplicationNotReachable(required []string, err error) error {
	return fmt.Errorf("%w: parent application services unreachable (required: %s) - deploy parent application first: %w", ErrDeploymentFailed, strings.Join(required, ", "), err)
}

func StripesConfigPlaceholdersUnresolved(placeholders []string) error {
	return fmt.Errorf("%w: stripes.config.js still contains placeholder(s) the CLI does not substitute, the UI build would fail on them: %s", ErrDeploymentFailed, strings.Join(placeholders, ", "))
}

func StripesConfigInvalid(key string, value string) error {
	return fmt.Errorf("%w: %s %q must be a path relative to the repository root, without \"..\"", ErrInvalidInput, key, value)
}

func StripesConfigMissing(key string, value string, repositoryURL string) error {
	return fmt.Errorf("%w: %s %q is not in the repository %s", ErrNotFound, key, value, repositoryURL)
}

func ModuleAlreadyInBaseApplication(moduleName, baseApplicationName string) error {
	return fmt.Errorf("%w: %s is already provided by application %s; use upgradeModule to change its version", ErrInvalidInput, moduleName, baseApplicationName)
}

// ==================== Module Errors ====================

func ModuleBuildToolNotFound(modulePath string) error {
	return fmt.Errorf("%w: no pom.xml, build.gradle, build.gradle.kts or grails-app directory found in %s or its service subdirectory, check that modulePath points to the cloned module repository root", ErrInvalidInput, modulePath)
}

func GradleWrapperNotFound(gradlewPath string) error {
	return fmt.Errorf("%w: Gradle Wrapper not found at %s, generate it by running 'gradle wrapper' in the module repository", ErrInvalidInput, gradlewPath)
}

func ModulesNotDeployed(expectedModules int) error {
	return fmt.Errorf("%d modules not deployed", expectedModules)
}

func ModuleNotReady(moduleName string) error {
	return fmt.Errorf("%w: module %s", ErrNotReady, moduleName)
}

func ModulePullFailed(imageName string, err error) error {
	return fmt.Errorf("%w: failed to pull module image %s: %w", ErrDeploymentFailed, imageName, err)
}

func SidecarDeployFailed(sidecarName string, err error) error {
	return fmt.Errorf("%w: failed to deploy sidecar %s: %w", ErrDeploymentFailed, sidecarName, err)
}

func ComposeUpFailed(label string, err error) error {
	return fmt.Errorf("%w: docker compose up for the %s containers: %w", ErrDeploymentFailed, label, err)
}

func SidecarVersionNotFound() error {
	return fmt.Errorf("%w: sidecar version in registry", ErrNotFound)
}

func SidecarImageBlank() error {
	return fmt.Errorf("%w: sidecar image is blank", ErrConfigMissing)
}

func LocalDescriptorNotFound(path, moduleName string) error {
	return fmt.Errorf("%w: local descriptor %s for module %s", ErrNotFound, path, moduleName)
}

func EmptyLineNotFound(id string) error {
	return fmt.Errorf("response does not contain an empty line using id %s", id)
}

func ImageKeyNotSet(imageName, fieldName string) error {
	return fmt.Errorf("%w: cannot run image %s, key %s not set in config", ErrConfigMissing, imageName, fieldName)
}

func ModuleDiscoveryNotFound(moduleName string) error {
	return fmt.Errorf("%w: module discovery %s in application", ErrNotFound, moduleName)
}

func ModuleDescriptorNotFound(moduleName, moduleVersion, descriptorPath string) error {
	return fmt.Errorf("%w: module descriptor for %s-%s at path %s", ErrNotFound, moduleName, moduleVersion, descriptorPath)
}

func ModulePathNotFound(modulePath string) error {
	return fmt.Errorf("module path does not exist: %s", modulePath)
}

func ModulePathAccessFailed(modulePath string, err error) error {
	return fmt.Errorf("failed to access module path %s: %w", modulePath, err)
}

func ModulePathNotDirectory(modulePath string) error {
	return fmt.Errorf("module path is not a directory: %s", modulePath)
}

// ==================== Tenant Errors ====================

func TenantNotFound(tenantName string) error {
	return fmt.Errorf("%w: tenant %s in config", ErrNotFound, tenantName)
}

func CentralTenantNotFound(consortiumName string) error {
	return fmt.Errorf("%w: central tenant in consortium %s", ErrNotFound, consortiumName)
}

func TenantNotCreated(tenantName string) error {
	return fmt.Errorf("%w: consortium tenant %s not created", ErrDeploymentFailed, tenantName)
}

// ==================== Entitlement Flow Errors ====================

// EntitlementAppliedError wraps a failure that follows an accepted entitlement request
type EntitlementAppliedError struct {
	Err error
}

func (e *EntitlementAppliedError) Error() string {
	return fmt.Sprintf("an entitlement request was accepted and stays in effect: %v", e.Err)
}

func (e *EntitlementAppliedError) Unwrap() error {
	return e.Err
}

func EntitlementApplied(err error) error {
	if err == nil {
		return nil
	}
	return &EntitlementAppliedError{Err: err}
}

func IsEntitlementApplied(err error) bool {
	var applied *EntitlementAppliedError
	return errors.As(err, &applied)
}

// FailedFlowStage describes a failed stage of an entitlement flow
type FailedFlowStage struct {
	Name         string
	Status       string
	ErrorType    string
	ErrorMessage string
}

func EntitlementFlowIDMissing(tenantName string) error {
	return fmt.Errorf("%w: flow id in the entitlement response of tenant %s", ErrNotFound, tenantName)
}

func EntitlementFlowPollFailed(flowID string, failedPolls int, err error) error {
	return fmt.Errorf("status request of entitlement flow %s failed %d times in a row: %w", flowID, failedPolls, err)
}

func EntitlementFlowResponseInvalid(flowID string, err error) error {
	return fmt.Errorf("status response of entitlement flow %s cannot be read: %w", flowID, err)
}

func EntitlementFlowStatusUnknown(flowID, status string) error {
	return fmt.Errorf("entitlement flow %s has the unknown status %q", flowID, status)
}

// A confirmation timeout fails every event publisher stage of the application, dozens of them with the same error,
// so the error lists only the first stages and caps each entry; the flow endpoint it names has the full list
const (
	maxListedFlowStages   = 5
	maxFlowStageDetailLen = 300
)

func EntitlementFlowFailed(tenantName, flowID, status string, stages []FailedFlowStage) error {
	var (
		details       = make([]string, 0, len(stages))
		untypedStages bool
		shortened     bool
	)
	for _, stage := range stages {
		detail := fmt.Sprintf("%s (%s)", stage.Name, stage.Status)
		switch {
		case stage.ErrorType != "" && stage.ErrorMessage != "":
			detail += fmt.Sprintf(": %s: %s", stage.ErrorType, stage.ErrorMessage)
		case stage.ErrorType != "":
			detail += fmt.Sprintf(": %s", stage.ErrorType)
		case stage.ErrorMessage != "":
			untypedStages = true
			detail += fmt.Sprintf(": %s (no error type)", stage.ErrorMessage)
		default:
			untypedStages = true
			detail += ": no error type or message"
		}
		if runes := []rune(detail); len(runes) > maxFlowStageDetailLen {
			detail = string(runes[:maxFlowStageDetailLen]) + "..."
			shortened = true
		}
		details = append(details, detail)
	}

	message := fmt.Sprintf("entitlement flow %s of tenant %s ended with status %s", flowID, tenantName, status)
	if len(details) == 0 {
		message += "; the flow reports no failed stage"
	} else {
		listed := details
		if len(details) > maxListedFlowStages {
			listed = details[:maxListedFlowStages]
			shortened = true
		}
		message += fmt.Sprintf("; failed stages: %s", strings.Join(listed, "; "))
		if omitted := len(details) - len(listed); omitted > 0 {
			message += fmt.Sprintf("; ... and %d more", omitted)
		}
	}
	if shortened {
		message += fmt.Sprintf("; full stage list: GET /entitlement-flows/%s?includeStages=true on mgr-tenant-entitlements", flowID)
	}
	if untypedStages {
		message += "; a stage without an error type may not have been confirmed within ASYNC_CONFIRMATION_TIMEOUT" +
			" (mgr-tenant-entitlements environment in the base profile)"
	}

	return fmt.Errorf("%w: %s; to recover, undeploy and redeploy the application", ErrDeploymentFailed, message)
}

// ==================== Search/Reindex Errors ====================

func ReindexJobHasErrors(jobErrors []any) error {
	return fmt.Errorf("reindex job has %d error(s): %+v", len(jobErrors), jobErrors)
}

func ReindexJobIDBlank() error {
	return errors.New("reindex job id is blank")
}

// ==================== Registry Errors ====================

func ApplicationDescriptorReadFailed(source string, err error) error {
	return fmt.Errorf("%w: failed to read application descriptor from %s: %w", ErrInvalidInput, source, err)
}

func ApplicationDescriptorNoModules(source string) error {
	return fmt.Errorf("%w: application descriptor from %s contains no modules or uiModules", ErrInvalidInput, source)
}

func LocalInstallFileNotFound(err error) error {
	return fmt.Errorf("%w: failed to find local install file: %w", ErrNotFound, err)
}

func FARFetchFailed(appID string, err error) error {
	return fmt.Errorf("%w: failed to fetch application %s from FAR: %w", ErrNotFound, appID, err)
}

func InvalidImageReference(imageName string, err error) error {
	return fmt.Errorf("%w: invalid image reference %s: %w", ErrInvalidInput, imageName, err)
}

func DockerConfigInvalid(detail string, err error) error {
	return fmt.Errorf("invalid Docker config: %s: %w", detail, err)
}

func RegistryAuthResolveFailed(serverAddress, helper string, err error) error {
	return fmt.Errorf("failed to resolve Docker registry credentials for %s via credential helper %s: %w", serverAddress, helper, err)
}

// ==================== Flag Errors ====================

func RegisterFlagCompletionFailed(err error) error {
	return fmt.Errorf("failed to register flag completion function: %w", err)
}

func MarkFlagRequiredFailed(flag FlagReader, err error) error {
	return fmt.Errorf("failed to mark %s flag as required: %w", flag.GetName(), err)
}

// ==================== Version Errors ====================

func VersionEmpty() error {
	return fmt.Errorf("%w: version cannot be empty", ErrInvalidInput)
}

func NotSnapshotVersion(version string) error {
	return fmt.Errorf("%w: %s is not a SNAPSHOT version with build number", ErrInvalidInput, version)
}

func InvalidSnapshotFormat(version string) error {
	return fmt.Errorf("%w: %s has invalid SNAPSHOT version format", ErrInvalidInput, version)
}

func InvalidBuildNumber(version string, err error) error {
	return fmt.Errorf("%w: invalid build number in version %s: %w", ErrInvalidInput, version, err)
}
