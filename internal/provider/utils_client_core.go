// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

type AriaClient struct {
	// Add whatever fields, client or connection info, etc. here you would need to setup to
	// communicate with the upstream API. Config holds the common attributes that can be
	// passed to the client on initialization.

	// Host must be a the URL to the base of the API.
	Host string

	// VROHost is the URL to the base of a standalone Orchestrator's API, e.g.
	// https://vro.example.net. Leave it empty when Orchestrator is embedded in Aria Automation:
	// the platform then serves vco/api itself. When set, every vco/api call is addressed to that
	// host instead, see ClientForPath.
	VROHost string

	// VROIntegrationName is the name of the Orchestrator integration to address, an alternative to
	// spelling its URL out in VROHost. Init resolves it against the integrations of the
	// organization and fills VROHost with the endpoint the platform reports. The two are mutually
	// exclusive.
	VROIntegrationName string

	// Tenant is the VCF 9 organization (tenant) name the refresh token belongs to.
	// When set, RefreshToken is exchanged for an access token using the VCF 9 API token flow
	// (POST tm/oauth/tenant/{tenant}/token) instead of the legacy Aria Automation 8.x flow
	// (POST iaas/api/login).
	Tenant string

	RefreshToken string `datapolicy:"token"`
	AccessToken  string `datapolicy:"token"`

	OKAPICallsLogLevel string
	KOAPICallsLogLevel string

	// Transport Layer.
	Insecure bool

	// UserAgent is an optional field that specifies the caller of this request.
	UserAgent string

	Context context.Context

	Client *resty.Client

	// VROClient is the client addressing VROHost, nil when Orchestrator is embedded.
	VROClient *resty.Client

	// Named read-write mutexes for managing resources
	Mutex *RWMutexKV
}

type AccessTokenResponse struct {
	TokenType string `json:"tokenType"`
	Token     string `json:"token"`
}

// VCFAccessTokenResponse is the response of the VCF 9 API token exchange
// (POST tm/oauth/tenant/{tenant}/token).
type VCFAccessTokenResponse struct {
	AccessToken string `json:"access_token"`
}

func (self *AriaClient) Init() diag.Diagnostics {

	diags := self.CheckConfig()
	if diags.HasError() {
		return diags
	}

	self.Client = self.NewRestyClient(self.Host)

	diags.Append(self.GetAccessToken()...)
	if !diags.HasError() {
		// Resolving an integration name is itself an API call, the access token has to be there.
		diags.Append(self.InitVROClient()...)
	}

	self.Mutex = NewRWMutexKV()

	return diags
}

// Build the client addressing the standalone Orchestrator, when one is configured. An integration
// name is resolved here rather than at configuration time, which is what lets a configuration name
// the Orchestrator instead of spelling its URL out.
func (self *AriaClient) InitVROClient() diag.Diagnostics {
	diags := diag.Diagnostics{}

	// Neither a host nor an integration name is the embedded Orchestrator, served by Aria itself.
	if len(self.VROHost) == 0 && len(self.VROIntegrationName) == 0 {
		return diags
	}

	if len(self.VROIntegrationName) > 0 {
		integration, someDiags := self.ReadOrchestratorIntegration(self.VROIntegrationName)
		diags.Append(someDiags...)
		if diags.HasError() {
			return diags
		}
		self.Debug(
			"Orchestrator integration %q is served at %s",
			integration.Name, integration.EndpointURI)
		someDiags = CheckOrchestratorHost(
			integration.EndpointURI,
			fmt.Sprintf("Integration %q reports", integration.Name))
		diags.Append(someDiags...)
		if diags.HasError() {
			return diags
		}
		self.VROHost = integration.EndpointURI
	}

	self.VROClient = self.NewRestyClient(self.VROHost)

	// A standalone Orchestrator shares Aria Automation's identity provider, the very same access
	// token authenticates against both.
	self.VROClient.SetAuthToken(self.AccessToken)

	return diags
}

// Return the Orchestrator integration named name, of the integrations of the organization.
func (self *AriaClient) ReadOrchestratorIntegration(
	name string,
) (IntegrationAPIModel, diag.Diagnostics) {
	description := fmt.Sprintf("Orchestrator integration %q", name)
	entries, diags := ReadIntegrations(self, description)
	if diags.HasError() {
		return IntegrationAPIModel{}, diags
	}
	return SelectIntegration(entries, ORCHESTRATOR_INTEGRATION_TYPE, name, description)
}

// Return a client addressing host, configured like every other client of this provider.
func (self AriaClient) NewRestyClient(host string) *resty.Client {
	client := resty.New()
	client.SetBaseURL(host)
	client.SetTimeout(300 * time.Second)
	client.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: self.Insecure})
	return client
}

func (self *AriaClient) CheckConfig() diag.Diagnostics {
	diags := diag.Diagnostics{}
	if len(self.Host) == 0 {
		diags.AddError("Missing host", "Host is required to request the API")
	}
	if len(self.VROHost) > 0 && len(self.VROIntegrationName) > 0 {
		diags.AddError(
			"Conflicting Orchestrator configuration",
			"Set either the Orchestrator host or the name of its integration, not both.")
	}
	diags.Append(CheckOrchestratorHost(self.VROHost, "Orchestrator host is")...)
	if len(self.RefreshToken) == 0 && len(self.AccessToken) == 0 {
		diags.AddError("Missing token", "Either refresh or access token is required")
	}
	return diags
}

// Return the diagnostics of an Orchestrator host the client would be unable to address. An empty
// host is the embedded Orchestrator and is not diagnosed. Origin names where the value comes from.
func CheckOrchestratorHost(host string, origin string) diag.Diagnostics {
	diags := diag.Diagnostics{}
	if len(host) == 0 {
		return diags
	}
	parsed, err := url.Parse(host)
	if err != nil || len(parsed.Host) == 0 ||
		(parsed.Scheme != "http" && parsed.Scheme != "https") {
		diags.AddError(
			"Invalid Orchestrator host",
			fmt.Sprintf(
				"%s %q, an absolute URL, scheme included, is required, "+
					"e.g. https://vro.your-company.net", origin, host))
	}
	return diags
}

func (self *AriaClient) GetAccessToken() diag.Diagnostics {
	diags := diag.Diagnostics{}

	// Refresh access token if refresh token is set and access token is empty
	if len(self.RefreshToken) > 0 && len(self.AccessToken) == 0 {
		self.Debug("Requesting a new API access token at %s", self.Host)

		var token string
		var err error

		if len(self.Tenant) > 0 {
			token, err = self.getVCFAccessToken()
		} else {
			token, err = self.getLegacyAccessToken()
		}
		if err != nil {
			diags.AddError("Unable to retrieve a valid access token", err.Error())
			return diags
		}

		self.AccessToken = token
	}

	if len(self.AccessToken) == 0 {
		diags.AddError(
			"Empty Access Token",
			"Access Token is empty, will be unable to make API calls")
		return diags
	}

	self.Client.SetAuthToken(self.AccessToken)

	return diags
}

// getLegacyAccessToken exchanges RefreshToken for an access token using the Aria Automation 8.x
// two-step flow, see https://kb.vmware.com/s/article/89129.
func (self *AriaClient) getLegacyAccessToken() (string, error) {
	var token AccessTokenResponse
	path := "iaas/api/login"
	response, err := self.R(path).
		SetHeader("Content-Type", "application/json").
		SetBody(map[string]string{"refreshToken": self.RefreshToken}).
		SetResult(&token).
		Post(path)
	if err := self.HandleAPIResponse(response, err, []int{200}); err != nil {
		return "", err
	}
	return token.Token, nil
}

// getVCFAccessToken exchanges RefreshToken (a VCF 9 API token) for an access token scoped to
// Tenant, using the VCF 9 "Authenticate using API token" flow. The endpoint is not versioned
// per-service like the rest of the API, so it bypasses R() and calls the underlying client
// directly.
func (self *AriaClient) getVCFAccessToken() (string, error) {
	var token VCFAccessTokenResponse
	path := fmt.Sprintf("tm/oauth/tenant/%s/token", self.Tenant)
	response, err := self.Client.R().
		SetFormData(map[string]string{
			"grant_type":    "refresh_token",
			"refresh_token": self.RefreshToken,
		}).
		SetResult(&token).
		Post(path)
	if err := self.HandleAPIResponse(response, err, []int{200}); err != nil {
		return "", err
	}
	return token.AccessToken, nil
}

// Return the client serving path. Orchestrator's own API (vco) is served by the standalone
// Orchestrator when one is configured. The vro paths belong to Aria Automation's Orchestrator
// gateway, a service of the platform rather than of Orchestrator, and stay on the main client.
func (self AriaClient) ClientForPath(path string) *resty.Client {
	if self.VROClient != nil && strings.HasPrefix(path, "vco") {
		return self.VROClient
	}
	return self.Client
}

// Return a new request insance with apiVersion header set, based on path.
func (self AriaClient) R(path string) *resty.Request {
	client := self.ClientForPath(path)
	if version := self.GetVersionFromPath(path); len(version) > 0 {
		return client.R().SetQueryParam("apiVersion", version)
	}
	return client.R()
}

func (self AriaClient) CreateIt(
	instance Model,
	instanceRaw APIModel,
	body any,
	statusCodes ...int,
) (*resty.Response, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	// Default status codes
	if len(statusCodes) == 0 {
		statusCodes = []int{201}
	}

	path := instance.CreatePath()
	response, err := self.R(path).SetBody(body).SetResult(&instanceRaw).Post(path)
	err = self.HandleAPIResponse(response, err, statusCodes)
	if err != nil {
		diags.AddError(
			"Client error",
			fmt.Sprintf("Unable to create %s, got error: %s", instance.String(), err))
	}
	return response, diags
}

func (self AriaClient) UpdateIt(
	instance Model,
	instanceRaw APIModel,
	body any,
	method string,
	statusCodes ...int,
) (*resty.Response, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	// Default status codes
	if len(statusCodes) == 0 {
		statusCodes = []int{200}
	}

	path := instance.UpdatePath()
	response, err := self.R(path).SetBody(body).SetResult(&instanceRaw).Execute(method, path)
	err = self.HandleAPIResponse(response, err, statusCodes)
	if err != nil {
		diags.AddError(
			"Client error",
			fmt.Sprintf("Unable to update %s, got error: %s", instance.String(), err))
	}
	return response, diags
}

func (self AriaClient) ReadIt(
	instance Model,
	instanceRaw APIModel,
	readPath ...string,
) (bool, *resty.Response, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	// Path may be given
	var path string
	if len(readPath) == 0 {
		path = instance.ReadPath()
	} else {
		path = readPath[0]
		if len(readPath) > 1 {
			diags.AddError(
				"Internal error",
				fmt.Sprintf("ReadIt - Must have at most 1 readPath, got %d", len(readPath)))
		}
	}

	if path == "" {
		diags.AddError("Internal error", "ReadIt - Instance cannot be retrieved (empty path).")
		return false, nil, diags
	}

	response, err := self.R(path).SetResult(&instanceRaw).Get(path)
	if err != nil {
		diags.AddError(
			"Client error",
			fmt.Sprintf("Unable to read %s, got error: %s", instance.String(), err))
		return false, response, diags
	}

	if response.StatusCode() == 404 {
		self.Debug("%s not found", instance.String())
		return false, response, diags
	}

	err = self.HandleAPIResponse(response, err, []int{200})
	if err != nil {
		diags.AddError(
			"Client error",
			fmt.Sprintf("Unable to read %s, got error: %s", instance.String(), err))
	}

	return true, response, diags
}

func (self AriaClient) DeleteIt(
	instance Model,
	conflictMaxAttemptsOptional ...int,
) diag.Diagnostics {
	// Default value, see https://stackoverflow.com/questions/19612449
	conflictMaxAttempts := 60
	if len(conflictMaxAttemptsOptional) > 0 {
		conflictMaxAttempts = conflictMaxAttemptsOptional[0]
	}

	diags := diag.Diagnostics{}
	name := instance.String()
	self.Debug("Deleting %s...", name)

	for attempt := 0; attempt <= conflictMaxAttempts; attempt++ {

		// Delete the resource
		deletePath := instance.DeletePath()
		response, err := self.R(deletePath).Delete(deletePath)
		err = self.HandleAPIResponse(response, err, []int{200, 204})
		if err != nil {
			// This is potentially an error that will be solved by the deletion of other resources.
			// We can retry the delete operation after some time to converge to desired state.
			if attempt < conflictMaxAttempts && response != nil && response.StatusCode() == 409 {
				time.Sleep(time.Duration(3) * time.Second) // TODO better with randomness?
				continue
			}
			// Either its not a conflict error either we have made sufficient attempts...
			diags.AddError(
				"Client error",
				fmt.Sprintf("Unable to delete %s, got error: %s", name, err))
			return diags
		}

		// Poll resource until deleted, but if we cant read it...
		readPath := instance.ReadPath()
		if len(readPath) == 0 {
			self.Debug("Deleted %s successfully (without polling)", name)
			return diags
		}

		for retry := range []int{0, 1, 2, 3, 4} {
			time.Sleep(time.Duration(retry) * time.Second)
			self.Debug("Poll %d of 5 - Check %s is deleted...", retry+1, name)

			response, err := self.R(readPath).Get(readPath)
			err = self.HandleAPIResponse(response, err, []int{200, 404})
			if err != nil {
				diags.AddError(
					"Client error",
					fmt.Sprintf("Unable to poll %s while deleting it, got error: %s", name, err))
				return diags
			}

			if response.StatusCode() == 404 {
				self.Debug("Deleted %s successfully", name)
				return diags
			}
		}
	}

	diags.AddError("Client error", fmt.Sprintf("Unable to delete %s, its still available!", name))
	return diags
}

func (self AriaClient) HandleAPIResponse(
	response *resty.Response,
	err error,
	statusCodes []int,
) error {

	// https://stackoverflow.com/questions/39595045/convert-int-array-to-string-separated-by
	var statusCodesString []string
	for _, i := range statusCodes {
		statusCodesString = append(statusCodesString, strconv.Itoa(i))
	}
	statusCodesText := strings.Join(statusCodesString, ", ")

	if err != nil {
		self.LogAPIResponseInfo(response, err, statusCodesText)
		return err
	}

	if !slices.Contains(statusCodes, response.StatusCode()) {
		err = fmt.Errorf(
			"API response status code %d (expected %s), Body: %s",
			response.StatusCode(),
			statusCodesText,
			response.String())
	}

	self.LogAPIResponseInfo(response, err, statusCodesText)
	return err
}

// Sensitive JSON keys whose values must be redacted in logs.
var sensitiveJSONKeys = map[string]bool{
	"access_token":      true,
	"password":          true,
	"refresh_token":     true,
	"refreshToken":      true,
	"systemCredentials": true,
	"token":             true,
	"value":             true,
}

// redactSensitiveKeys walks a JSON structure and replaces sensitive values with "<REDACTED>".
func redactSensitiveKeys(data any) any {
	switch v := data.(type) {
	case map[string]any:
		for key, val := range v {
			if sensitiveJSONKeys[key] {
				v[key] = "<REDACTED>"
			} else {
				v[key] = redactSensitiveKeys(val)
			}
		}
		return v
	case []any:
		for i, val := range v {
			v[i] = redactSensitiveKeys(val)
		}
		return v
	default:
		return data
	}
}

func redactJSON(raw []byte) []byte {
	var data any
	if json.Unmarshal(raw, &data) != nil {
		return raw
	}
	redactSensitiveKeys(data)
	result, err := json.MarshalIndent(data, "", "\t")
	if err != nil {
		return raw
	}
	return result
}

func (self AriaClient) LogAPIResponseInfo(
	response *resty.Response,
	err error,
	statusCodesText string,
) {
	if response == nil {
		self.Error("API call failed (no response): %s", err)
		return
	}
	request := response.Request
	requestBody, requestBodyErr := json.MarshalIndent(request.Body, "", "\t")
	if requestBodyErr != nil {
		requestBody = []byte("<body>")
	}
	requestBody = redactJSON(requestBody)

	var responseBody []byte
	if strings.Contains(request.URL, "icon/api/icons") && request.Method == "GET" {
		responseBody = []byte("<THE ICON>")
	} else {
		responseBody = redactJSON(response.Body())
	}

	level := self.OKAPICallsLogLevel
	if err != nil {
		level = self.KOAPICallsLogLevel
	}

	self.Log(level, "%s", strings.Join([]string{
		"",
		"Request Info:",
		fmt.Sprintf("  URL         : %s", request.URL),
		fmt.Sprintf("  Method      : %s", request.Method),
		fmt.Sprintf("  Body        : %s", requestBody),
		"Response Info:",
		fmt.Sprintf("  Error       : %s", err),
		fmt.Sprintf("  Status Code : %d", response.StatusCode()),
		fmt.Sprintf("  Expected    : %s", statusCodesText),
		fmt.Sprintf("  Status      : %s", response.Status()),
		fmt.Sprintf("  Proto       : %s", response.Proto()),
		fmt.Sprintf("  Time        : %s", response.Time()),
		fmt.Sprintf("  Received At : %s", response.ReceivedAt()),
		fmt.Sprintf("  Body        : %s", responseBody),
	}, "\n"))
}

func (self AriaClient) GetIdFromLocation(response *resty.Response) (string, error) {
	location, err := url.Parse(response.Header().Get("Location"))
	if err != nil {
		return "", err
	}

	parts := strings.Split(location.Path, "/")
	return parts[len(parts)-1], nil
}

// Return the API version to request for path, and whether the service serving path is known.
func (self AriaClient) LookupVersionFromPath(path string) (string, bool) {
	// TODO Take first element of path before /, then map it (faster)
	if strings.HasPrefix(path, "abx") {
		return ABX_API_VERSION, true
	}
	if strings.HasPrefix(path, "blueprint") {
		return BLUEPRINT_API_VERSION, true
	}
	if strings.HasPrefix(path, "catalog") {
		return CATALOG_API_VERSION, true
	}
	if strings.HasPrefix(path, "deployment") {
		return DEPLOYMENT_API_VERSION, true
	}
	if strings.HasPrefix(path, "event-broker") {
		return EVENT_BROKER_API_VERSION, true
	}
	if strings.HasPrefix(path, "form-service") {
		return FORM_API_VERSION, true
	}
	if strings.HasPrefix(path, "iaas") {
		return IAAS_API_VERSION, true
	}
	if strings.HasPrefix(path, "icon") {
		return ICON_API_VERSION, true
	}
	if strings.HasPrefix(path, "platform") {
		return PLATFORM_API_VERSION, true
	}
	if strings.HasPrefix(path, "policy") {
		return POLICY_API_VERSION, true
	}
	if strings.HasPrefix(path, "project-service") {
		return PROJECT_API_VERSION, true
	}
	if strings.HasPrefix(path, "properties") {
		return BLUEPRINT_API_VERSION, true
	}
	if strings.HasPrefix(path, "vco") {
		return ORCHESTRATOR_API_VERSION, true
	}
	if strings.HasPrefix(path, "vro") {
		return ORCHESTRATOR_GATEWAY_API_VERSION, true
	}
	return "", false
}

func (self AriaClient) GetVersionFromPath(path string) string {
	version, found := self.LookupVersionFromPath(path)
	if !found {
		// Panic is intentional: this is a programming bug, not a runtime error.
		panic(fmt.Sprintf("GetVersionFromPath Not Implemented for path %s", path))
	}
	return version
}
