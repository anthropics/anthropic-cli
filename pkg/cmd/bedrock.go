package cmd

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/anthropics/anthropic-sdk-go/v2/bedrock"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/urfave/cli/v3"
)

var bedrockBaseURLNoticeOnce sync.Once

// bedrockPlatform holds the inputs that address Amazon Bedrock. The SDK's
// bedrock package builds the URLs and signs the requests.
type bedrockPlatform struct {
	Region string
	// APIKey is only for display: the SDK reads AWS_BEARER_TOKEN_BEDROCK itself
	// and sends it as a bearer token instead of signing.
	APIKey string
	// BaseURL replaces both regional endpoints and is used as given.
	BaseURL string
}

func bedrockFromRoot(root *cli.Command) bedrockPlatform {
	return bedrockPlatform{
		Region:  root.String("bedrock-region"),
		APIKey:  os.Getenv("AWS_BEARER_TOKEN_BEDROCK"),
		BaseURL: root.String("bedrock-base-url"),
	}
}

// AnySet reports whether the user addressed Bedrock at all. Only the region
// counts: AWS_REGION, AWS_PROFILE and AWS_BEARER_TOKEN_BEDROCK are set on AWS
// machines for other tools, and the base URL doesn't count in any tier.
func (b bedrockPlatform) AnySet() bool {
	return b.Region != ""
}

// host is where this tier sends requests, except those controlPlaneHost gets.
func (b bedrockPlatform) host() string {
	return cmp.Or(b.BaseURL, fmt.Sprintf("https://bedrock-runtime.%s.amazonaws.com", b.Region))
}

// controlPlaneHost is where the beta:bedrock:* commands and `ant apply` send
// their requests.
func (b bedrockPlatform) controlPlaneHost() string {
	return cmp.Or(b.BaseURL, fmt.Sprintf("https://bedrock.%s.amazonaws.com/anthropic", b.Region))
}

func (b bedrockPlatform) noteIgnoredBaseURL(w io.Writer, baseURL string) {
	if baseURL == "" {
		return
	}
	bedrockBaseURLNoticeOnce.Do(func() {
		fmt.Fprintf(w,
			"Note: --base-url / ANTHROPIC_BASE_URL is not used with Bedrock credentials; requests go to %s. To send them elsewhere: --bedrock-base-url / ANTHROPIC_BEDROCK_BASE_URL.\n",
			cmp.Or(b.BaseURL, "Amazon Bedrock in "+b.Region))
	})
}

func (b bedrockPlatform) requestOptions(ctx context.Context) ([]option.RequestOption, error) {
	if err := ValidateBaseURL(b.BaseURL, "--bedrock-base-url / ANTHROPIC_BEDROCK_BASE_URL"); err != nil {
		return nil, err
	}
	cfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(b.Region))
	if err != nil {
		return nil, fmt.Errorf("%w\n"+
			"  Credentials come from the AWS default credential chain (AWS_PROFILE, environment keys, an IAM role).\n"+
			"  If AWS_BEARER_TOKEN_BEDROCK is set, its value is sent as a bearer token and requests aren't signed.\n"+
			"  Region: --bedrock-region / ANTHROPIC_BEDROCK_REGION", err)
	}
	opts := []option.RequestOption{bedrock.WithConfig(cfg)}
	if b.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(b.BaseURL))
	}
	return opts, nil
}

// requireBedrock refuses a beta:bedrock:* command that another credential tier
// would send: its body, IAM role ARNs included, would go to that tier's host.
func requireBedrock(cmd *cli.Command, sources []string) error {
	if !isBedrockCommand(cmd) || bedrockInUse(cmd) {
		return nil
	}
	// --base-url on the command line is allowed where the request goes there: the
	// other cloud tiers ignore it. ANTHROPIC_BASE_URL sets the same flag, so a
	// value equal to the variable's doesn't count.
	if flag := cmd.String("base-url"); flag != os.Getenv("ANTHROPIC_BASE_URL") && flag == currentBaseURL(cmd) {
		return nil
	}
	inUse := "no credentials are configured"
	if len(sources) > 0 {
		inUse = "this run signs in with " + sources[0]
	}
	return fmt.Errorf("%s runs only on Amazon Bedrock, and %s.\n"+
		"  Region: --bedrock-region / ANTHROPIC_BEDROCK_REGION\n"+
		"  An API key, an auth token, a profile named with --profile, federation, Google Cloud, AWS and Foundry settings\n"+
		"  take precedence over the region, so unset them. `ant auth status` shows which is in use.",
		cmd.FullName(), inUse)
}

func isBedrockCommand(cmd *cli.Command) bool {
	return slices.ContainsFunc(cmd.Lineage(), func(c *cli.Command) bool {
		return strings.HasPrefix(c.Name, "beta:bedrock:")
	})
}
