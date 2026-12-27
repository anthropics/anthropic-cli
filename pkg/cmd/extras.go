package cmd

// Hand-written additions to the codegen-owned Command tree. Anything that
// must survive a regen lives here rather than in the generated files.

import (
	"cmp"
	"os"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/urfave/cli/v3"
)

// extraClientFlags are the global flags that map onto SDK request options,
// shared by every client construction site (getDefaultRequestOptions,
// newWorkerClient).
type extraClientFlags struct {
	BaseURL string
	// Sent as the anthropic-workspace-id header. Picks the workspace for API keys
	// that have access to multiple workspaces.
	WorkspaceID string
}

// extraClientFlagsFromCmd reads the client-level flags. urfave/cli resolves a
// flag name leaf-first, so a subcommand that redeclares a name shadows the
// root flag of the same name.
func extraClientFlagsFromCmd(cmd *cli.Command) extraClientFlags {
	return extraClientFlags{
		// A subcommand's --base-url (e.g. beta:worker) means the same thing as the
		// root's and is meant to override it, so the leaf-first lookup is right.
		BaseURL: cmp.Or(cmd.String("base-url"), os.Getenv("ANTHROPIC_BASE_URL")),
		// A subcommand's --workspace-id is a different parameter: on the admin
		// commands it is the workspace being operated on (`/workspaces/{workspace_id}`
		// or a body field), not the `anthropic-workspace-id` header that scopes the
		// credential. Only the root flag / ANTHROPIC_WORKSPACE_ID feeds the header.
		WorkspaceID: cmd.Root().String("workspace-id"),
	}
}

// profileFlagInUse reports whether --profile chooses the credential for requests.
// Its token isn't sent to ANTHROPIC_BASE_URL, which callers unset because the Go
// SDK reads it too.
func profileFlagInUse(root *cli.Command) bool {
	return root.String("profile") != "" && !credentialFromStdin(root, "api-key") && !credentialFromStdin(root, "auth-token")
}

// checkBaseURLEnv reports an ANTHROPIC_BASE_URL without a scheme. If flag (""
// in a command that ignores --base-url) replaces the variable, it unsets it
// instead, because the Go SDK reads it too.
func checkBaseURLEnv(flag string) error {
	env := os.Getenv("ANTHROPIC_BASE_URL")
	err := ValidateBaseURL(env, "ANTHROPIC_BASE_URL")
	if err != nil && flag != "" && flag != env {
		return os.Unsetenv("ANTHROPIC_BASE_URL")
	}
	return err
}

func (o extraClientFlags) requestOptions() []option.RequestOption {
	var opts []option.RequestOption
	if o.WorkspaceID != "" {
		opts = append(opts, option.WithHeader("anthropic-workspace-id", o.WorkspaceID))
	}
	if o.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(o.BaseURL))
	}
	return opts
}

// customHeadersFromEnv reads ANTHROPIC_CUSTOM_HEADERS, which
// WithoutEnvironmentDefaults keeps the SDK from reading. A credential in it
// doesn't replace that of a profile named by --profile.
func customHeadersFromEnv(root *cli.Command) []option.RequestOption {
	var opts []option.RequestOption
	for _, line := range strings.Split(os.Getenv("ANTHROPIC_CUSTOM_HEADERS"), "\n") {
		name, value, ok := strings.Cut(line, ":")
		name = strings.TrimSpace(name)
		credential := strings.EqualFold(name, "Authorization") || strings.EqualFold(name, "X-Api-Key")
		if ok && !(credential && profileFlagInUse(root)) {
			opts = append(opts, option.WithHeader(name, strings.TrimSpace(value)))
		}
	}
	return opts
}

// init runs after cmd.go's, which builds Command — package-level init
// functions run in filename order, and "extras.go" sorts after "cmd.go".
// Hand-written commands are registered here for that reason.
func init() {
	Command.Commands = append(Command.Commands, &applyCommand)

	// cmd.go leaves both hooks unset, so nothing generated is replaced here.
	Command.Before = otelBefore
	Command.After = otelAfter

	// No env source, so that a typed --base-url differs from ANTHROPIC_BASE_URL,
	// which extraClientFlagsFromCmd reads.
	for _, f := range Command.Flags {
		if sf, ok := f.(*cli.StringFlag); ok && sf.Name == "base-url" {
			sf.Usage += ". Defaults to ANTHROPIC_BASE_URL (not used with --profile), then the profile's base_url."
		}
	}
	Command.Flags = append(Command.Flags,
		&cli.BoolFlag{
			Name:  "api-key-stdin",
			Usage: "Read the API key from standard input (e.g. op read op://vault/anthropic/key | ant --api-key-stdin models list). Consumes stdin, so the request body must come from flags.",
		},
		&cli.BoolFlag{
			Name:  "auth-token-stdin",
			Usage: "Read the bearer auth token from standard input. Consumes stdin, so the request body must come from flags.",
		},
		&cli.StringFlag{
			Name: "profile",
			// No env source, so that IsSet tells the flag from the variable.
			Usage: "Named auth profile to use, even if ANTHROPIC_API_KEY or ANTHROPIC_AUTH_TOKEN is set. Defaults to ANTHROPIC_PROFILE, then the active profile from active_config.",
		},
		&cli.StringFlag{
			Name:    "identity-token",
			Usage:   "Signed OIDC JWT for federation (jwt-bearer grant). Mutually exclusive with --identity-token-file.",
			Sources: cli.EnvVars("ANTHROPIC_IDENTITY_TOKEN"),
		},
		&cli.StringFlag{
			Name:    "identity-token-file",
			Usage:   "Path to a file containing a signed OIDC JWT for federation. Re-read on every request, supporting rotating tokens (K8s projected SA, GitHub Actions OIDC).",
			Sources: cli.EnvVars("ANTHROPIC_IDENTITY_TOKEN_FILE"),
		},
		&cli.StringFlag{
			Name:    "federation-rule",
			Usage:   "Tagged ID of the OIDC federation rule (fdrl_...).",
			Sources: cli.EnvVars("ANTHROPIC_FEDERATION_RULE_ID"),
		},
		&cli.StringFlag{
			Name:    "organization-id",
			Usage:   "Anthropic organization UUID for federation token minting.",
			Sources: cli.EnvVars("ANTHROPIC_ORGANIZATION_ID"),
		},
		&cli.StringFlag{
			Name:    "service-account-id",
			Usage:   "Optional service-account tagged ID (svac_...) for target_type=SERVICE_ACCOUNT federation rules.",
			Sources: cli.EnvVars("ANTHROPIC_SERVICE_ACCOUNT_ID"),
		},
		&cli.StringFlag{
			Name:    "workspace-id",
			Usage:   "Workspace ID (wrkspc_...) to send as the anthropic-workspace-id header. Only needed for API keys that aren't scoped to a single workspace. On Claude Platform on AWS, use --aws-workspace-id.",
			Sources: cli.EnvVars("ANTHROPIC_WORKSPACE_ID"),
		},
		&cli.StringFlag{
			Name:    "google-cloud-project",
			Usage:   "Google Cloud project ID. Setting this, --google-cloud-location or --google-cloud-workspace-id sends requests to Claude Models on Google Cloud (Anthropic managed), signed in with Google Application Default Credentials. Defaults to the credentials' project.",
			Sources: cli.EnvVars("ANTHROPIC_GOOGLE_CLOUD_PROJECT"),
		},
		&cli.StringFlag{
			Name:    "google-cloud-location",
			Usage:   "Google Cloud location for Claude Models on Google Cloud (Anthropic managed). Defaults to global.",
			Sources: cli.EnvVars("ANTHROPIC_GOOGLE_CLOUD_LOCATION"),
		},
		&cli.StringFlag{
			Name:    "google-cloud-workspace-id",
			Usage:   "Workspace ID (wrkspc_...) to address on Claude Models on Google Cloud (Anthropic managed). It is part of the gateway URL there, so --workspace-id is not needed.",
			Sources: cli.EnvVars("ANTHROPIC_GOOGLE_CLOUD_WORKSPACE_ID"),
		},
		&cli.StringFlag{
			Name:    "google-cloud-base-url",
			Usage:   "Override the gateway URL for Claude Models on Google Cloud (Anthropic managed), once another --google-cloud-* flag has selected it. Google credentials are sent only here or to the gateway, never to --base-url.",
			Sources: cli.EnvVars("ANTHROPIC_GOOGLE_CLOUD_BASE_URL"),
		},
		&cli.StringFlag{
			Name:  "aws-region",
			Usage: "AWS region for Claude Platform on AWS. Setting this, --aws-workspace-id or an AWS API key sends requests to Claude Platform on AWS. Without an API key they are signed with AWS credentials from the default credential chain. Defaults to AWS_REGION, then AWS_DEFAULT_REGION.",
		},
		&cli.StringFlag{
			Name:    "aws-workspace-id",
			Usage:   "Workspace ID (wrkspc_...) to address on Claude Platform on AWS. It is sent as the anthropic-workspace-id header there, so --workspace-id is not needed.",
			Sources: cli.EnvVars("ANTHROPIC_AWS_WORKSPACE_ID"),
		},
		&cli.BoolFlag{
			Name:  "aws-api-key-stdin",
			Usage: "Read an API key for Claude Platform on AWS from standard input, instead of signing with AWS credentials (or set ANTHROPIC_AWS_API_KEY). Consumes stdin, so the request body must come from flags.",
		},
		&cli.StringFlag{
			Name:    "aws-base-url",
			Usage:   "Override the gateway URL for Claude Platform on AWS, once --aws-region, --aws-workspace-id or an AWS API key has selected it. AWS credentials are sent only here or to the gateway, never to --base-url.",
			Sources: cli.EnvVars("ANTHROPIC_AWS_BASE_URL"),
		},
		&cli.StringFlag{
			Name:  "foundry-resource",
			Usage: "Microsoft Foundry resource name, as in https://{resource}.services.ai.azure.com. Setting this, a Foundry API key or a Microsoft Entra ID token sends requests to Claude in Microsoft Foundry. Defaults to ANTHROPIC_FOUNDRY_RESOURCE, which doesn't do that on its own.",
		},
		&cli.BoolFlag{
			Name:  "foundry-api-key-stdin",
			Usage: "Read an API key for Claude in Microsoft Foundry from standard input (or set ANTHROPIC_FOUNDRY_API_KEY). Consumes stdin, so the request body must come from flags.",
		},
		&cli.BoolFlag{
			Name:  "foundry-auth-token-stdin",
			Usage: "Read a Microsoft Entra ID access token for Claude in Microsoft Foundry from standard input, instead of an API key (or set ANTHROPIC_FOUNDRY_AUTH_TOKEN). Consumes stdin, so the request body must come from flags.",
		},
		&cli.StringFlag{
			Name:    "foundry-base-url",
			Usage:   "Full base URL for Claude in Microsoft Foundry, including the /anthropic path, instead of --foundry-resource. Foundry credentials are sent only here or to the resource, never to --base-url.",
			Sources: cli.EnvVars("ANTHROPIC_FOUNDRY_BASE_URL"),
		},
		&cli.StringFlag{
			Name:    "bedrock-region",
			Usage:   "AWS region for Amazon Bedrock. Setting this sends requests to Amazon Bedrock, signed with AWS credentials from the default credential chain. If AWS_BEARER_TOKEN_BEDROCK is set, its value is sent as a bearer token and requests aren't signed. The beta:bedrock:* commands need it. AWS_REGION doesn't set it.",
			Sources: cli.EnvVars("ANTHROPIC_BEDROCK_REGION"),
		},
		&cli.StringFlag{
			Name:    "bedrock-base-url",
			Usage:   "Full base URL for Amazon Bedrock, once --bedrock-region has selected it. It replaces the regional endpoints for every request and is used exactly as given, so add the /anthropic path if the beta:bedrock:* commands need it there. AWS credentials are sent only here or to the regional endpoints, never to --base-url.",
			Sources: cli.EnvVars("ANTHROPIC_BEDROCK_BASE_URL"),
		},
	)
}
