package cmd

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/anthropics/anthropic-cli/v2/internal/autocomplete"
	"github.com/anthropics/anthropic-cli/v2/internal/requestflag"
	"github.com/urfave/cli/v3"
)

var (
	Command            *cli.Command
	CommandErrorBuffer bytes.Buffer
)

var environmentVariables = map[string]string{
	"ANTHROPIC_API_KEY":    "A credential for API requests",
	"ANTHROPIC_AUTH_TOKEN": "A credential for API requests",
	"FORCE_COLOR":          "Color the output, even when it is piped. 0 or false turns color off. Overrides every other color setting",
	"NO_COLOR":             "Do not color the output",
	"PAGER":                "The program that pages long output (default: less)",
}

func init() {
	Command = &cli.Command{
		Name:      "ant",
		Usage:     "CLI for the Claude Developer Platform",
		Suggest:   true,
		Version:   Version,
		ErrWriter: &CommandErrorBuffer,
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:  "debug",
				Usage: "Enable debug logging",
			},
			&cli.StringFlag{
				Name:        "base-url",
				DefaultText: "url",
				Usage:       "Override the base URL for API requests",
				Validator: func(baseURL string) error {
					return ValidateBaseURL(baseURL, "--base-url")
				},
			},
			&cli.StringFlag{
				Name:  "format",
				Usage: "The format for displaying response data (one of: " + strings.Join(OutputFormats, ", ") + ")",
				Value: "auto",
				Validator: func(format string) error {
					if !slices.Contains(OutputFormats, strings.ToLower(format)) {
						return fmt.Errorf("format must be one of: %s", strings.Join(OutputFormats, ", "))
					}
					return nil
				},
			},
			&cli.StringFlag{
				Name:  "format-error",
				Usage: "The format for displaying error data (one of: " + strings.Join(OutputFormats, ", ") + ")",
				Value: "auto",
				Validator: func(format string) error {
					if !slices.Contains(OutputFormats, strings.ToLower(format)) {
						return fmt.Errorf("format must be one of: %s", strings.Join(OutputFormats, ", "))
					}
					return nil
				},
			},
			&cli.StringFlag{
				Name:  "transform",
				Usage: "The GJSON transformation for data output.",
			},
			&cli.StringFlag{
				Name:  "transform-error",
				Usage: "The GJSON transformation for errors.",
			},
			&cli.BoolFlag{
				Name:    "raw-output",
				Aliases: []string{"r"},
				Usage:   "If the result is a string, print it without JSON quotes. This can be useful for making output transforms talk to non-JSON-based systems.",
			},
			&cli.BoolWithInverseFlag{
				Name:        "color",
				Usage:       "Color the output, even when it is piped. --no-color turns color off",
				HideDefault: true,
				Action: func(context.Context, *cli.Command, bool) error {
					// init chose the profile before the flags were parsed.
					setLipGlossColorProfile()
					return nil
				},
			},
			&requestflag.Flag[string]{
				Name:    "webhook-key",
				Sources: cli.EnvVars("ANTHROPIC_WEBHOOK_SIGNING_KEY"),
			},
			&cli.IntFlag{
				Name:  "max-retries",
				Usage: "Maximum number of retries for failed API requests (0 to disable)",
				Value: 3,
				Validator: func(n int) error {
					if n < 0 || n > 10 {
						return fmt.Errorf("max-retries must be between 0 and 10")
					}
					return nil
				},
			},
		},
		Commands: []*cli.Command{
			{
				Name:     "messages",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messagesCreate,
					&messagesCountTokens,
				},
			},
			{
				Name:     "messages:batches",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messagesBatchesCreate,
					&messagesBatchesRetrieve,
					&messagesBatchesList,
					&messagesBatchesDelete,
					&messagesBatchesCancel,
					&messagesBatchesResults,
				},
			},
			{
				Name:     "models",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&modelsRetrieve,
					&modelsList,
				},
			},
			{
				Name:     "files",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&filesList,
					&filesDelete,
					&filesDownload,
					&filesRetrieveMetadata,
					&filesUpload,
				},
			},
			{
				Name:     "skills",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&skillsCreate,
					&skillsRetrieve,
					&skillsList,
					&skillsDelete,
				},
			},
			{
				Name:     "skills:versions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&skillsVersionsCreate,
					&skillsVersionsRetrieve,
					&skillsVersionsList,
					&skillsVersionsDelete,
				},
			},
			{
				Name:     "user-profiles",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&userProfilesCreate,
					&userProfilesRetrieve,
					&userProfilesUpdate,
					&userProfilesList,
					&userProfilesDelete,
				},
			},
			{
				Name:     "user-profiles:action-urls",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&userProfilesActionURLsCreate,
				},
			},
			{
				Name:     "organization",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationRetrieve,
				},
			},
			{
				Name:     "organization:api-keys",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationAPIKeysRetrieve,
					&organizationAPIKeysUpdate,
					&organizationAPIKeysList,
				},
			},
			{
				Name:     "organization:external-keys",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationExternalKeysCreate,
					&organizationExternalKeysRetrieve,
					&organizationExternalKeysUpdate,
					&organizationExternalKeysList,
					&organizationExternalKeysDelete,
					&organizationExternalKeysValidate,
				},
			},
			{
				Name:     "organization:federation:issuers",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationFederationIssuersCreate,
					&organizationFederationIssuersRetrieve,
					&organizationFederationIssuersUpdate,
					&organizationFederationIssuersList,
					&organizationFederationIssuersArchive,
				},
			},
			{
				Name:     "organization:federation:rules",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationFederationRulesCreate,
					&organizationFederationRulesRetrieve,
					&organizationFederationRulesUpdate,
					&organizationFederationRulesList,
					&organizationFederationRulesArchive,
				},
			},
			{
				Name:     "organization:federation:rules:workspaces",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationFederationRulesWorkspacesList,
					&organizationFederationRulesWorkspacesAdd,
					&organizationFederationRulesWorkspacesRemove,
				},
			},
			{
				Name:     "organization:invites",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationInvitesCreate,
					&organizationInvitesRetrieve,
					&organizationInvitesList,
					&organizationInvitesDelete,
				},
			},
			{
				Name:     "organization:service-accounts",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationServiceAccountsCreate,
					&organizationServiceAccountsRetrieve,
					&organizationServiceAccountsUpdate,
					&organizationServiceAccountsList,
					&organizationServiceAccountsArchive,
				},
			},
			{
				Name:     "organization:service-accounts:workspaces",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationServiceAccountsWorkspacesList,
					&organizationServiceAccountsWorkspacesAdd,
					&organizationServiceAccountsWorkspacesRemove,
				},
			},
			{
				Name:     "organization:users",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationUsersRetrieve,
					&organizationUsersUpdate,
					&organizationUsersList,
					&organizationUsersRemove,
				},
			},
			{
				Name:     "organization:workspaces",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationWorkspacesCreate,
					&organizationWorkspacesRetrieve,
					&organizationWorkspacesUpdate,
					&organizationWorkspacesList,
					&organizationWorkspacesArchive,
				},
			},
			{
				Name:     "organization:workspaces:rate-limits",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationWorkspacesRateLimitsUpdate,
					&organizationWorkspacesRateLimitsList,
				},
			},
			{
				Name:     "organization:workspaces:members",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationWorkspacesMembersRetrieve,
					&organizationWorkspacesMembersUpdate,
					&organizationWorkspacesMembersList,
					&organizationWorkspacesMembersAdd,
					&organizationWorkspacesMembersRemove,
				},
			},
			{
				Name:     "organization:workspaces:service-accounts",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationWorkspacesServiceAccountsRetrieve,
					&organizationWorkspacesServiceAccountsUpdate,
					&organizationWorkspacesServiceAccountsList,
					&organizationWorkspacesServiceAccountsAdd,
					&organizationWorkspacesServiceAccountsRemove,
				},
			},
			{
				Name:     "organization:rate-limits",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationRateLimitsList,
				},
			},
			{
				Name:     "organization:compliance-settings",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationComplianceSettingsRetrieve,
					&organizationComplianceSettingsUpdate,
				},
			},
			{
				Name:     "organization:analytics:summaries",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationAnalyticsSummariesList,
				},
			},
			{
				Name:     "organization:analytics:users",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationAnalyticsUsersList,
				},
			},
			{
				Name:     "organization:analytics:apps:chat:projects",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationAnalyticsAppsChatProjectsList,
				},
			},
			{
				Name:     "organization:analytics:connectors",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationAnalyticsConnectorsList,
				},
			},
			{
				Name:     "organization:analytics:plugins",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationAnalyticsPluginsList,
				},
			},
			{
				Name:     "organization:analytics:skills",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationAnalyticsSkillsList,
				},
			},
			{
				Name:     "organization:analytics:artifacts",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationAnalyticsArtifactsList,
				},
			},
			{
				Name:     "organization:spend-limits:effective",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationSpendLimitsEffectiveList,
				},
			},
			{
				Name:     "organization:spend-limits:increase-requests",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationSpendLimitsIncreaseRequestsRetrieve,
					&organizationSpendLimitsIncreaseRequestsList,
					&organizationSpendLimitsIncreaseRequestsApprove,
					&organizationSpendLimitsIncreaseRequestsDeny,
				},
			},
			{
				Name:     "organization:rbac-groups",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationRBACGroupsCreate,
					&organizationRBACGroupsRetrieve,
					&organizationRBACGroupsUpdate,
					&organizationRBACGroupsList,
					&organizationRBACGroupsDelete,
				},
			},
			{
				Name:     "organization:rbac-groups:members",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationRBACGroupsMembersList,
					&organizationRBACGroupsMembersAdd,
					&organizationRBACGroupsMembersRemove,
				},
			},
			{
				Name:     "organization:rbac-roles",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationRBACRolesRetrieve,
					&organizationRBACRolesList,
				},
			},
			{
				Name:     "organization:rbac-roles:permissions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationRBACRolesPermissionsList,
				},
			},
			{
				Name:     "organization:plugins",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationPluginsCreate,
					&organizationPluginsRetrieve,
					&organizationPluginsUpdate,
					&organizationPluginsList,
					&organizationPluginsDelete,
				},
			},
			{
				Name:     "organization:plugins:versions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationPluginsVersionsCreate,
					&organizationPluginsVersionsRetrieve,
					&organizationPluginsVersionsList,
					&organizationPluginsVersionsDownload,
				},
			},
			{
				Name:     "organization:plugins:installation-settings",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationPluginsInstallationSettingsUpdate,
					&organizationPluginsInstallationSettingsList,
					&organizationPluginsInstallationSettingsRemove,
				},
			},
			{
				Name:     "organization:plugins:shares",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationPluginsSharesList,
				},
			},
			{
				Name:     "organization:plugin-marketplaces",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationPluginMarketplacesRetrieve,
					&organizationPluginMarketplacesUpdate,
					&organizationPluginMarketplacesList,
					&organizationPluginMarketplacesValidateArchive,
					&organizationPluginMarketplacesValidateRepository,
				},
			},
			{
				Name:     "organization:telemetry-destinations",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationTelemetryDestinationsCreate,
					&organizationTelemetryDestinationsRetrieve,
					&organizationTelemetryDestinationsUpdate,
					&organizationTelemetryDestinationsList,
					&organizationTelemetryDestinationsDelete,
					&organizationTelemetryDestinationsTest,
				},
			},
			{
				Name:     "organization:telemetry-destinations:workspaces",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationTelemetryDestinationsWorkspacesList,
					&organizationTelemetryDestinationsWorkspacesAdd,
					&organizationTelemetryDestinationsWorkspacesRemove,
				},
			},
			{
				Name:     "organization:academy:enrollments",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationAcademyEnrollmentsList,
				},
			},
			{
				Name:     "beta:models",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaModelsRetrieve,
					&betaModelsList,
				},
			},
			{
				Name:     "beta:messages",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaMessagesCreate,
					&betaMessagesCountTokens,
				},
			},
			{
				Name:     "beta:messages:batches",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaMessagesBatchesCreate,
					&betaMessagesBatchesRetrieve,
					&betaMessagesBatchesList,
					&betaMessagesBatchesDelete,
					&betaMessagesBatchesCancel,
					&betaMessagesBatchesResults,
				},
			},
			{
				Name:     "beta:agents",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaAgentsCreate,
					&betaAgentsRetrieve,
					&betaAgentsUpdate,
					&betaAgentsList,
					&betaAgentsArchive,
				},
			},
			{
				Name:     "beta:agents:versions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaAgentsVersionsList,
				},
			},
			{
				Name:     "beta:environments",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaEnvironmentsCreate,
					&betaEnvironmentsRetrieve,
					&betaEnvironmentsUpdate,
					&betaEnvironmentsList,
					&betaEnvironmentsDelete,
					&betaEnvironmentsArchive,
				},
			},
			{
				Name:     "beta:environments:work",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaEnvironmentsWorkRetrieve,
					&betaEnvironmentsWorkUpdate,
					&betaEnvironmentsWorkList,
					&betaEnvironmentsWorkAck,
					&betaEnvironmentsWorkHeartbeat,
					&betaEnvironmentsWorkPoll,
					&betaEnvironmentsWorkStats,
					&betaEnvironmentsWorkStop,
				},
			},
			{
				Name:     "beta:sessions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaSessionsCreate,
					&betaSessionsRetrieve,
					&betaSessionsUpdate,
					&betaSessionsList,
					&betaSessionsDelete,
					&betaSessionsArchive,
				},
			},
			{
				Name:     "beta:sessions:events",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaSessionsEventsList,
					&betaSessionsEventsSend,
					&betaSessionsEventsStream,
				},
			},
			{
				Name:     "beta:sessions:resources",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaSessionsResourcesRetrieve,
					&betaSessionsResourcesUpdate,
					&betaSessionsResourcesList,
					&betaSessionsResourcesDelete,
					&betaSessionsResourcesAdd,
				},
			},
			{
				Name:     "beta:sessions:threads",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaSessionsThreadsRetrieve,
					&betaSessionsThreadsList,
					&betaSessionsThreadsArchive,
				},
			},
			{
				Name:     "beta:sessions:threads:events",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaSessionsThreadsEventsList,
					&betaSessionsThreadsEventsStream,
				},
			},
			{
				Name:     "beta:deployments",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaDeploymentsCreate,
					&betaDeploymentsRetrieve,
					&betaDeploymentsUpdate,
					&betaDeploymentsList,
					&betaDeploymentsArchive,
					&betaDeploymentsPause,
					&betaDeploymentsRun,
					&betaDeploymentsUnpause,
				},
			},
			{
				Name:     "beta:deployment-runs",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaDeploymentRunsRetrieve,
					&betaDeploymentRunsList,
				},
			},
			{
				Name:     "beta:vaults",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaVaultsCreate,
					&betaVaultsRetrieve,
					&betaVaultsUpdate,
					&betaVaultsList,
					&betaVaultsDelete,
					&betaVaultsArchive,
				},
			},
			{
				Name:     "beta:vaults:credentials",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaVaultsCredentialsCreate,
					&betaVaultsCredentialsRetrieve,
					&betaVaultsCredentialsUpdate,
					&betaVaultsCredentialsList,
					&betaVaultsCredentialsDelete,
					&betaVaultsCredentialsArchive,
					&betaVaultsCredentialsMCPOAuthValidate,
				},
			},
			{
				Name:     "beta:memory-stores",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaMemoryStoresCreate,
					&betaMemoryStoresRetrieve,
					&betaMemoryStoresUpdate,
					&betaMemoryStoresList,
					&betaMemoryStoresDelete,
					&betaMemoryStoresArchive,
				},
			},
			{
				Name:     "beta:memory-stores:memories",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaMemoryStoresMemoriesCreate,
					&betaMemoryStoresMemoriesRetrieve,
					&betaMemoryStoresMemoriesUpdate,
					&betaMemoryStoresMemoriesList,
					&betaMemoryStoresMemoriesDelete,
				},
			},
			{
				Name:     "beta:memory-stores:memory-versions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaMemoryStoresMemoryVersionsRetrieve,
					&betaMemoryStoresMemoryVersionsList,
					&betaMemoryStoresMemoryVersionsRedact,
				},
			},
			{
				Name:     "beta:files",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaFilesList,
					&betaFilesDelete,
					&betaFilesDownload,
					&betaFilesRetrieveMetadata,
					&betaFilesUpload,
				},
			},
			{
				Name:     "beta:skills",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaSkillsCreate,
					&betaSkillsRetrieve,
					&betaSkillsList,
					&betaSkillsDelete,
				},
			},
			{
				Name:     "beta:skills:versions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaSkillsVersionsCreate,
					&betaSkillsVersionsRetrieve,
					&betaSkillsVersionsList,
					&betaSkillsVersionsDelete,
					&betaSkillsVersionsDownload,
				},
			},
			{
				Name:     "beta:user-profiles",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaUserProfilesCreate,
					&betaUserProfilesRetrieve,
					&betaUserProfilesUpdate,
					&betaUserProfilesList,
					&betaUserProfilesDelete,
					&betaUserProfilesCreateEnrollmentURL,
				},
			},
			&workerCommand,
			{
				Name:     "beta:user-profiles:action-urls",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaUserProfilesActionURLsCreate,
				},
			},
			{
				Name:     "beta:user-profiles:eligibility-lists",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaUserProfilesEligibilityListsRetrieve,
					&betaUserProfilesEligibilityListsList,
					&betaUserProfilesEligibilityListsDownload,
				},
			},
			{
				Name:     "beta:user-profiles:providers:google:data-controls",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaUserProfilesProvidersGoogleDataControlsRetrieve,
					&betaUserProfilesProvidersGoogleDataControlsUpdate,
				},
			},
			{
				Name:     "beta:dreams",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaDreamsCreate,
					&betaDreamsRetrieve,
					&betaDreamsList,
					&betaDreamsArchive,
					&betaDreamsCancel,
				},
			},
			{
				Name:     "beta:tunnels",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaTunnelsCreate,
					&betaTunnelsRetrieve,
					&betaTunnelsList,
					&betaTunnelsArchive,
					&betaTunnelsRevealToken,
					&betaTunnelsRotateToken,
				},
			},
			{
				Name:     "beta:tunnels:certificates",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaTunnelsCertificatesCreate,
					&betaTunnelsCertificatesRetrieve,
					&betaTunnelsCertificatesList,
					&betaTunnelsCertificatesArchive,
				},
			},
			{
				Name:     "beta:compliance:review:cases",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaComplianceReviewCasesRetrieve,
					&betaComplianceReviewCasesList,
					&betaComplianceReviewCasesRespond,
				},
			},
			{
				Name:     "beta:compliance:review:notices",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaComplianceReviewNoticesList,
				},
			},
			{
				Name:     "beta:compliance:review:items",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaComplianceReviewItemsRetrieve,
				},
			},
			{
				Name:     "beta:organization",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationRetrieve,
				},
			},
			{
				Name:     "beta:organization:api-keys",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationAPIKeysRetrieve,
					&betaOrganizationAPIKeysUpdate,
					&betaOrganizationAPIKeysList,
				},
			},
			{
				Name:     "beta:organization:external-keys",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationExternalKeysCreate,
					&betaOrganizationExternalKeysRetrieve,
					&betaOrganizationExternalKeysUpdate,
					&betaOrganizationExternalKeysList,
					&betaOrganizationExternalKeysDelete,
					&betaOrganizationExternalKeysValidate,
				},
			},
			{
				Name:     "beta:organization:federation:issuers",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationFederationIssuersCreate,
					&betaOrganizationFederationIssuersRetrieve,
					&betaOrganizationFederationIssuersUpdate,
					&betaOrganizationFederationIssuersList,
					&betaOrganizationFederationIssuersArchive,
				},
			},
			{
				Name:     "beta:organization:federation:rules",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationFederationRulesCreate,
					&betaOrganizationFederationRulesRetrieve,
					&betaOrganizationFederationRulesUpdate,
					&betaOrganizationFederationRulesList,
					&betaOrganizationFederationRulesArchive,
				},
			},
			{
				Name:     "beta:organization:federation:rules:workspaces",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationFederationRulesWorkspacesList,
					&betaOrganizationFederationRulesWorkspacesAdd,
					&betaOrganizationFederationRulesWorkspacesRemove,
				},
			},
			{
				Name:     "beta:organization:invites",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationInvitesCreate,
					&betaOrganizationInvitesRetrieve,
					&betaOrganizationInvitesList,
					&betaOrganizationInvitesDelete,
				},
			},
			{
				Name:     "beta:organization:service-accounts",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationServiceAccountsCreate,
					&betaOrganizationServiceAccountsRetrieve,
					&betaOrganizationServiceAccountsUpdate,
					&betaOrganizationServiceAccountsList,
					&betaOrganizationServiceAccountsArchive,
				},
			},
			{
				Name:     "beta:organization:service-accounts:workspaces",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationServiceAccountsWorkspacesList,
					&betaOrganizationServiceAccountsWorkspacesAdd,
					&betaOrganizationServiceAccountsWorkspacesRemove,
				},
			},
			{
				Name:     "beta:organization:external-storage",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationExternalStorageCreate,
					&betaOrganizationExternalStorageRetrieve,
					&betaOrganizationExternalStorageUpdate,
					&betaOrganizationExternalStorageList,
					&betaOrganizationExternalStorageDelete,
					&betaOrganizationExternalStorageActivate,
				},
			},
			{
				Name:     "beta:organization:providers:google:projects:data-controls",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationProvidersGoogleProjectsDataControlsRetrieve,
					&betaOrganizationProvidersGoogleProjectsDataControlsUpdate,
				},
			},
			{
				Name:     "beta:organization:users",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationUsersRetrieve,
					&betaOrganizationUsersUpdate,
					&betaOrganizationUsersList,
					&betaOrganizationUsersRemove,
					&betaOrganizationUsersSignOut,
				},
			},
			{
				Name:     "beta:organization:workspaces",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationWorkspacesCreate,
					&betaOrganizationWorkspacesRetrieve,
					&betaOrganizationWorkspacesUpdate,
					&betaOrganizationWorkspacesList,
					&betaOrganizationWorkspacesArchive,
				},
			},
			{
				Name:     "beta:organization:workspaces:rate-limits",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationWorkspacesRateLimitsUpdate,
					&betaOrganizationWorkspacesRateLimitsList,
				},
			},
			{
				Name:     "beta:organization:workspaces:members",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationWorkspacesMembersRetrieve,
					&betaOrganizationWorkspacesMembersUpdate,
					&betaOrganizationWorkspacesMembersList,
					&betaOrganizationWorkspacesMembersAdd,
					&betaOrganizationWorkspacesMembersRemove,
				},
			},
			{
				Name:     "beta:organization:workspaces:service-accounts",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationWorkspacesServiceAccountsRetrieve,
					&betaOrganizationWorkspacesServiceAccountsUpdate,
					&betaOrganizationWorkspacesServiceAccountsList,
					&betaOrganizationWorkspacesServiceAccountsAdd,
					&betaOrganizationWorkspacesServiceAccountsRemove,
				},
			},
			{
				Name:     "beta:organization:rate-limits",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationRateLimitsList,
				},
			},
			{
				Name:     "beta:organization:compliance-settings",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationComplianceSettingsRetrieve,
					&betaOrganizationComplianceSettingsUpdate,
				},
			},
			{
				Name:     "beta:organization:ip-allowlist",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationIPAllowlistRetrieve,
					&betaOrganizationIPAllowlistUpdate,
				},
			},
			{
				Name:     "beta:organization:analytics:summaries",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationAnalyticsSummariesList,
				},
			},
			{
				Name:     "beta:organization:analytics:users",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationAnalyticsUsersList,
				},
			},
			{
				Name:     "beta:organization:analytics:apps:chat:projects",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationAnalyticsAppsChatProjectsList,
				},
			},
			{
				Name:     "beta:organization:analytics:projects",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationAnalyticsProjectsList,
				},
			},
			{
				Name:     "beta:organization:analytics:connectors",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationAnalyticsConnectorsList,
				},
			},
			{
				Name:     "beta:organization:analytics:plugins",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationAnalyticsPluginsList,
				},
			},
			{
				Name:     "beta:organization:analytics:skills",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationAnalyticsSkillsList,
				},
			},
			{
				Name:     "beta:organization:analytics:artifacts",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationAnalyticsArtifactsList,
				},
			},
			{
				Name:     "beta:organization:analytics:usage",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationAnalyticsUsageList,
				},
			},
			{
				Name:     "beta:organization:analytics:cost",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationAnalyticsCostList,
				},
			},
			{
				Name:     "beta:organization:analytics:usage-report",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationAnalyticsUsageReportList,
				},
			},
			{
				Name:     "beta:organization:analytics:user-usage-report",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationAnalyticsUserUsageReportList,
				},
			},
			{
				Name:     "beta:organization:analytics:cost-report",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationAnalyticsCostReportList,
				},
			},
			{
				Name:     "beta:organization:analytics:user-cost-report",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationAnalyticsUserCostReportList,
				},
			},
			{
				Name:     "beta:organization:spend-limits",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationSpendLimitsRetrieve,
					&betaOrganizationSpendLimitsList,
					&betaOrganizationSpendLimitsDelete,
					&betaOrganizationSpendLimitsSet,
				},
			},
			{
				Name:     "beta:organization:spend-limits:effective",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationSpendLimitsEffectiveList,
				},
			},
			{
				Name:     "beta:organization:spend-limits:increase-requests",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationSpendLimitsIncreaseRequestsRetrieve,
					&betaOrganizationSpendLimitsIncreaseRequestsList,
					&betaOrganizationSpendLimitsIncreaseRequestsApprove,
					&betaOrganizationSpendLimitsIncreaseRequestsDeny,
				},
			},
			{
				Name:     "beta:organization:rbac-groups",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationRBACGroupsCreate,
					&betaOrganizationRBACGroupsRetrieve,
					&betaOrganizationRBACGroupsUpdate,
					&betaOrganizationRBACGroupsList,
					&betaOrganizationRBACGroupsDelete,
				},
			},
			{
				Name:     "beta:organization:rbac-groups:members",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationRBACGroupsMembersList,
					&betaOrganizationRBACGroupsMembersAdd,
					&betaOrganizationRBACGroupsMembersRemove,
				},
			},
			{
				Name:     "beta:organization:rbac-roles",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationRBACRolesRetrieve,
					&betaOrganizationRBACRolesList,
				},
			},
			{
				Name:     "beta:organization:rbac-roles:permissions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationRBACRolesPermissionsList,
				},
			},
			{
				Name:     "beta:organization:plugins",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationPluginsCreate,
					&betaOrganizationPluginsRetrieve,
					&betaOrganizationPluginsUpdate,
					&betaOrganizationPluginsList,
					&betaOrganizationPluginsDelete,
				},
			},
			{
				Name:     "beta:organization:plugins:versions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationPluginsVersionsCreate,
					&betaOrganizationPluginsVersionsRetrieve,
					&betaOrganizationPluginsVersionsList,
					&betaOrganizationPluginsVersionsDownload,
				},
			},
			{
				Name:     "beta:organization:plugins:installation-settings",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationPluginsInstallationSettingsUpdate,
					&betaOrganizationPluginsInstallationSettingsList,
					&betaOrganizationPluginsInstallationSettingsRemove,
				},
			},
			{
				Name:     "beta:organization:plugins:shares",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationPluginsSharesList,
				},
			},
			{
				Name:     "beta:organization:plugin-marketplaces",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationPluginMarketplacesRetrieve,
					&betaOrganizationPluginMarketplacesUpdate,
					&betaOrganizationPluginMarketplacesList,
					&betaOrganizationPluginMarketplacesValidateArchive,
					&betaOrganizationPluginMarketplacesValidateRepository,
				},
			},
			{
				Name:     "beta:organization:academy:enrollments",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationAcademyEnrollmentsList,
				},
			},
			{
				Name:     "beta:organization:connectors",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationConnectorsRetrieve,
					&betaOrganizationConnectorsList,
				},
			},
			{
				Name:     "beta:organization:connectors:rbac-roles",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationConnectorsRBACRolesList,
				},
			},
			{
				Name:     "beta:organization:connector-requests",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationConnectorRequestsRetrieve,
					&betaOrganizationConnectorRequestsList,
					&betaOrganizationConnectorRequestsApprove,
					&betaOrganizationConnectorRequestsDeny,
				},
			},
			{
				Name:     "beta:organization:connector-requests:requesters",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationConnectorRequestsRequestersList,
				},
			},
			{
				Name:     "beta:organization:connector-request-blocks",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationConnectorRequestBlocksRetrieve,
					&betaOrganizationConnectorRequestBlocksList,
					&betaOrganizationConnectorRequestBlocksDelete,
					&betaOrganizationConnectorRequestBlocksSet,
				},
			},
			{
				Name:     "beta:organization:telemetry-destinations",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationTelemetryDestinationsCreate,
					&betaOrganizationTelemetryDestinationsRetrieve,
					&betaOrganizationTelemetryDestinationsUpdate,
					&betaOrganizationTelemetryDestinationsList,
					&betaOrganizationTelemetryDestinationsDelete,
					&betaOrganizationTelemetryDestinationsTest,
				},
			},
			{
				Name:     "beta:organization:telemetry-destinations:workspaces",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationTelemetryDestinationsWorkspacesList,
					&betaOrganizationTelemetryDestinationsWorkspacesAdd,
					&betaOrganizationTelemetryDestinationsWorkspacesRemove,
				},
			},
			{
				Name:     "beta:organization:webhooks",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationWebhooksCreate,
					&betaOrganizationWebhooksRetrieve,
					&betaOrganizationWebhooksUpdate,
					&betaOrganizationWebhooksList,
					&betaOrganizationWebhooksDelete,
					&betaOrganizationWebhooksRegenerateSigningSecret,
				},
			},
			{
				Name:     "beta:organization:apps:project-tag-keys",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationAppsProjectTagKeysRetrieve,
					&betaOrganizationAppsProjectTagKeysList,
				},
			},
			{
				Name:     "beta:organization:apps:project-tag-keys:values",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationAppsProjectTagKeysValuesCreate,
					&betaOrganizationAppsProjectTagKeysValuesList,
				},
			},
			{
				Name:     "beta:organization:apps:projects:tags",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationAppsProjectsTagsRetrieve,
					&betaOrganizationAppsProjectsTagsUpdate,
				},
			},
			{
				Name:     "beta:organization:claude-code:managed-settings:configuration",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationClaudeCodeManagedSettingsConfigurationRetrieve,
					&betaOrganizationClaudeCodeManagedSettingsConfigurationUpdate,
				},
			},
			{
				Name:     "beta:organization:claude-code:managed-settings:rbac-groups",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationClaudeCodeManagedSettingsRBACGroupsRetrieve,
					&betaOrganizationClaudeCodeManagedSettingsRBACGroupsList,
					&betaOrganizationClaudeCodeManagedSettingsRBACGroupsDelete,
					&betaOrganizationClaudeCodeManagedSettingsRBACGroupsSet,
				},
			},
			{
				Name:     "beta:organization:claude-code:managed-settings:rbac-group-default",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationClaudeCodeManagedSettingsRBACGroupDefaultRetrieve,
					&betaOrganizationClaudeCodeManagedSettingsRBACGroupDefaultUpdate,
				},
			},
			{
				Name:     "beta:organization:claude-tag:slack-channels",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationClaudeTagSlackChannelsCreate,
					&betaOrganizationClaudeTagSlackChannelsRetrieve,
					&betaOrganizationClaudeTagSlackChannelsUpdate,
					&betaOrganizationClaudeTagSlackChannelsList,
					&betaOrganizationClaudeTagSlackChannelsDelete,
				},
			},
			{
				Name:     "beta:organization:claude-tag:slack-workspaces",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationClaudeTagSlackWorkspacesRetrieve,
					&betaOrganizationClaudeTagSlackWorkspacesUpdate,
					&betaOrganizationClaudeTagSlackWorkspacesList,
				},
			},
			{
				Name:     "beta:organization:claude-tag:bundles",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationClaudeTagBundlesCreate,
					&betaOrganizationClaudeTagBundlesRetrieve,
					&betaOrganizationClaudeTagBundlesUpdate,
					&betaOrganizationClaudeTagBundlesList,
				},
			},
			{
				Name:     "beta:organization:claude-tag:bundles:plugins",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationClaudeTagBundlesPluginsRetrieve,
					&betaOrganizationClaudeTagBundlesPluginsUpdate,
				},
			},
			{
				Name:     "beta:organization:claude-tag:bundles:repositories",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationClaudeTagBundlesRepositoriesRetrieve,
					&betaOrganizationClaudeTagBundlesRepositoriesUpdate,
				},
			},
			{
				Name:     "beta:organization:claude-tag:bundles:credentials",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationClaudeTagBundlesCredentialsCreate,
					&betaOrganizationClaudeTagBundlesCredentialsRetrieve,
					&betaOrganizationClaudeTagBundlesCredentialsUpdate,
					&betaOrganizationClaudeTagBundlesCredentialsList,
					&betaOrganizationClaudeTagBundlesCredentialsDelete,
				},
			},
			{
				Name:     "beta:organization:claude-tag:bundles:domains",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationClaudeTagBundlesDomainsCreate,
					&betaOrganizationClaudeTagBundlesDomainsRetrieve,
					&betaOrganizationClaudeTagBundlesDomainsUpdate,
					&betaOrganizationClaudeTagBundlesDomainsList,
					&betaOrganizationClaudeTagBundlesDomainsDelete,
				},
			},
			{
				Name:     "beta:organization:claude-tag:bundles:targets",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaOrganizationClaudeTagBundlesTargetsCreate,
					&betaOrganizationClaudeTagBundlesTargetsRetrieve,
					&betaOrganizationClaudeTagBundlesTargetsList,
					&betaOrganizationClaudeTagBundlesTargetsDelete,
				},
			},
			{
				Name:     "beta:bedrock:agents",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaBedrockAgentsCreate,
					&betaBedrockAgentsRetrieve,
					&betaBedrockAgentsUpdate,
					&betaBedrockAgentsList,
					&betaBedrockAgentsArchive,
				},
			},
			{
				Name:     "beta:bedrock:agents:versions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaBedrockAgentsVersionsList,
				},
			},
			{
				Name:     "beta:bedrock:sessions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaBedrockSessionsCreate,
					&betaBedrockSessionsRetrieve,
					&betaBedrockSessionsUpdate,
					&betaBedrockSessionsList,
					&betaBedrockSessionsDelete,
					&betaBedrockSessionsArchive,
				},
			},
			{
				Name:     "beta:bedrock:sessions:events",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaBedrockSessionsEventsList,
					&betaBedrockSessionsEventsSend,
					&betaBedrockSessionsEventsStream,
				},
			},
			{
				Name:     "beta:bedrock:sessions:threads",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaBedrockSessionsThreadsRetrieve,
					&betaBedrockSessionsThreadsList,
					&betaBedrockSessionsThreadsArchive,
				},
			},
			{
				Name:     "beta:bedrock:sessions:threads:events",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaBedrockSessionsThreadsEventsList,
					&betaBedrockSessionsThreadsEventsStream,
				},
			},
			{
				Name:     "beta:bedrock:memory-stores",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaBedrockMemoryStoresCreate,
					&betaBedrockMemoryStoresRetrieve,
					&betaBedrockMemoryStoresUpdate,
					&betaBedrockMemoryStoresList,
					&betaBedrockMemoryStoresDelete,
					&betaBedrockMemoryStoresArchive,
				},
			},
			{
				Name:     "beta:bedrock:memory-stores:memories",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaBedrockMemoryStoresMemoriesCreate,
					&betaBedrockMemoryStoresMemoriesRetrieve,
					&betaBedrockMemoryStoresMemoriesUpdate,
					&betaBedrockMemoryStoresMemoriesList,
					&betaBedrockMemoryStoresMemoriesDelete,
				},
			},
			{
				Name:     "beta:bedrock:memory-stores:memory-versions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaBedrockMemoryStoresMemoryVersionsRetrieve,
					&betaBedrockMemoryStoresMemoryVersionsList,
					&betaBedrockMemoryStoresMemoryVersionsRedact,
				},
			},
			{
				Name:            "@manpages",
				Usage:           "Generate documentation for 'man'",
				UsageText:       "ant @manpages [-o ant.1] [--gzip]",
				Hidden:          true,
				Action:          generateManpages,
				HideHelpCommand: true,
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "output",
						Aliases: []string{"o"},
						Usage:   "write manpages to the given folder",
						Value:   "man",
					},
					&cli.BoolFlag{
						Name:    "gzip",
						Aliases: []string{"z"},
						Usage:   "output gzipped manpage files to .gz",
						Value:   true,
					},
					&cli.BoolFlag{
						Name:  "text",
						Usage: "output uncompressed text files",
						Value: false,
					},
				},
			},
			{
				Name:            "__complete",
				Hidden:          true,
				HideHelpCommand: true,
				Action:          autocomplete.ExecuteShellCompletion,
			},
			{
				Name:            "@completion",
				Hidden:          true,
				HideHelpCommand: true,
				Action:          autocomplete.OutputCompletionScript,
			},
		},
	}
	setLipGlossColorProfile()
	cli.HelpPrinter = printHelp
	cli.ShowSubcommandHelp = showSubcommandHelp
}

func generateManpages(ctx context.Context, c *cli.Command) error {
	manpage := renderManpage(Command)
	dir := c.String("output")
	err := os.MkdirAll(filepath.Join(dir, "man1"), 0755)
	if err != nil {
		// handle error
	}
	if c.Bool("text") {
		file, err := os.Create(filepath.Join(dir, "man1", "ant.1"))
		if err != nil {
			return err
		}
		defer file.Close()
		if _, err := file.WriteString(manpage); err != nil {
			return err
		}
	}
	if c.Bool("gzip") {
		file, err := os.Create(filepath.Join(dir, "man1", "ant.1.gz"))
		if err != nil {
			return err
		}
		defer file.Close()
		gzWriter := gzip.NewWriter(file)
		defer gzWriter.Close()
		_, err = gzWriter.Write([]byte(manpage))
		if err != nil {
			return err
		}
	}
	fmt.Fprintf(c.Writer, "Wrote manpages to %s\n", dir)
	return nil
}
