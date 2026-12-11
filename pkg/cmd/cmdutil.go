package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"net/http/httputil"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/anthropics/anthropic-cli/v2/internal/jsonview"
	"github.com/anthropics/anthropic-cli/v2/internal/termsafe"
	"github.com/anthropics/anthropic-sdk-go/v2/config"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/term"
	"github.com/itchyny/json2yaml"
	"github.com/muesli/reflow/wrap"
	"github.com/muesli/termenv"
	"github.com/tidwall/gjson"
	"github.com/tidwall/pretty"
	"github.com/urfave/cli/v3"
)

var OutputFormats = []string{"auto", "explore", "json", "jsonl", "pretty", "raw", "yaml"}

const environmentVariablesHelp = `
ENVIRONMENT VARIABLES:{{range $name, $usage := .Metadata.EnvironmentVariables}}
   {{$name}}{{"\t"}}{{$usage}}{{end}}

   A variable that sets a flag is shown beside that flag.
`

const environmentVariablesManpage = `
# ENVIRONMENT
{{range $name, $usage := .Command.Metadata.EnvironmentVariables}}
**{{$name}}**: {{$usage}}
{{end}}
A variable that sets a flag is shown beside that flag in --help.
`

// ValidateBaseURL checks that a base URL is correctly prefixed with a protocol scheme and produces a better
// error message than the person would see otherwise if it doesn't.
func ValidateBaseURL(value, source string) error {
	if value != "" && !strings.HasPrefix(value, "http://") && !strings.HasPrefix(value, "https://") {
		return fmt.Errorf("%s %q is missing a scheme (expected http:// or https://)", source, value)
	}
	return nil
}

// One-shot guards for stderr notices. Reassigned to a fresh sync.Once by
// tests via a reset helper.
var (
	multiAuthWarnOnce     sync.Once
	clientIDDefaultedOnce sync.Once
)

func getDefaultRequestOptions(cmd *cli.Command) []option.RequestOption {
	if profileFlagInUse(cmd.Root()) {
		os.Unsetenv("ANTHROPIC_BASE_URL")
	}
	if err := checkBaseURLEnv(cmd.String("base-url")); err != nil {
		// TODO: same os.Exit wart as the OAuth resolution failure below.
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	opts := []option.RequestOption{
		// The CLI walks the 5-tier credential chain itself (below), so opt
		// out of the SDK's environment-based autoloader (anthropic-go#758).
		// Without this, anthropic.NewClient would prepend DefaultClientOptions()
		// — which independently loads a profile via option.WithConfig and emits
		// its own shadow-warning — duplicating both the resolution work and the
		// diagnostic. With this marker, the SDK contributes only the production
		// base-URL default; warnIfMultipleAuthSources below is the sole
		// multi-auth diagnostic.
		option.WithoutEnvironmentDefaults(),
		option.WithHeader("User-Agent", fmt.Sprintf("Anthropic/CLI %s", Version)),
		option.WithHeader("X-Stainless-Lang", "cli"),
		option.WithHeader("X-Stainless-Package-Version", Version),
		option.WithHeader("X-Stainless-Runtime", "cli"),
		option.WithHeader("X-Stainless-CLI-Command", cmd.FullName()),
	}
	// Credential flags are global; read them from the root so a generated
	// subcommand's same-named local flag (e.g. a --service-account-id path
	// param) can't shadow them under urfave/cli's leaf-first lookup.
	root := cmd.Root()
	if err := applyStdinCredential(root); err != nil {
		// TODO: same os.Exit wart as the OAuth resolution failure below.
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	// Credential precedence:
	//   1. --api-key-stdin / ANTHROPIC_API_KEY
	//   2. --auth-token-stdin / ANTHROPIC_AUTH_TOKEN
	//   3. profile named by --profile / ANTHROPIC_PROFILE (explicit)
	//   4. ANTHROPIC_FEDERATION_RULE_ID + ANTHROPIC_ORGANIZATION_ID +
	//      ANTHROPIC_IDENTITY_TOKEN[_FILE]
	//   5. --google-cloud-project / --google-cloud-location /
	//      --google-cloud-workspace-id or their ANTHROPIC_GOOGLE_CLOUD_* env vars:
	//      Claude Models on Google Cloud (Anthropic managed), Google Application
	//      Default Credentials
	//   6. --aws-workspace-id / --aws-region / --aws-api-key-stdin or
	//      ANTHROPIC_AWS_WORKSPACE_ID / ANTHROPIC_AWS_API_KEY
	//      (Claude Platform on AWS, AWS credentials or an AWS API key)
	//   7. --foundry-resource / --foundry-api-key-stdin /
	//      --foundry-auth-token-stdin or ANTHROPIC_FOUNDRY_API_KEY /
	//      ANTHROPIC_FOUNDRY_AUTH_TOKEN
	//      (Claude in Microsoft Foundry, an API key or an Entra ID token)
	//   8. --bedrock-region / ANTHROPIC_BEDROCK_REGION
	//      (Amazon Bedrock, AWS credentials)
	//   9. profile from active_config → "default" (implicit)
	// The explicit/implicit profile split means: a profile you named beats
	// federation env vars and the Google Cloud, AWS, Foundry and Bedrock
	// settings (you asked for it), but those beat a profile that just happened
	// to be lying around in active_config.
	// With --profile itself, unlike ANTHROPIC_PROFILE, ANTHROPIC_API_KEY and
	// ANTHROPIC_AUTH_TOKEN are not used at all.
	apiKey, apiKeySet := anthropicCredential(root, "api-key")
	authToken, authTokenSet := anthropicCredential(root, "auth-token")
	cfg, profileExplicit := loadProfileIfUsable(root)
	fed := federationFromRoot(root)
	fedAnySet := fed.AnySet()
	gc := googleCloudFromRoot(root)
	gcAnySet := gc.AnySet()
	aw := awsFromRoot(root)
	fd := foundryFromRoot(root)
	br := bedrockFromRoot(root)
	extra := extraClientFlagsFromCmd(cmd)
	customHeaders := customHeadersFromEnv(root)
	apiKeySrc, authTokenSrc, envVar := "", "", ""
	if apiKeySet {
		apiKeySrc = credentialSourceLabel(root, "api-key")
		envVar = credentialEnvVar(root, "api-key")
	}
	if authTokenSet {
		authTokenSrc = credentialSourceLabel(root, "auth-token")
		envVar = credentialEnvVar(root, "auth-token")
	}
	if err := requireNamedProfile(root); err != nil && !apiKeySet && !authTokenSet {
		// TODO: same os.Exit wart as the OAuth resolution failure below.
		fmt.Fprintln(termsafe.Stderr, err)
		os.Exit(1)
	}
	profile, _ := activeProfile(root)
	sources := authSources(apiKeySrc, authTokenSrc, cfg != nil && profileExplicit, fedAnySet, gcAnySet, aw.AnySet(), fd.AnySet(), br.AnySet(), cfg != nil && !profileExplicit)
	warnIfMultipleAuthSources(sources, cfg != nil, envVar, profile)
	if err := requireBedrock(cmd, sources); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	useProfile := func() {
		opts = append(opts, option.WithConfigQuiet(cfg))
		if cfg.AuthenticationInfo != nil && cfg.AuthenticationInfo.Type == config.AuthenticationTypeUserOAuth {
			// User-OAuth beta header. WithHeaderAdd appends — WithHeader
			// would overwrite (Header.Set), clobbering any --beta flag the
			// user passed. The SDK middleware appends its own value too;
			// the server selects the one matching the credential type.
			// TODO: drop once the SDK selects the header value per credential type.
			opts = append(opts, option.WithHeaderAdd("anthropic-beta", betaUserOAuth))
			profile, dir := activeProfile(root)
			creds, _, credsErr := readCredentials(cfg, dir, profile)
			granted := profileGrantedScope(creds, credsErr, resolveRequestedScope("", cfg))
			opts = append(opts, option.WithMiddleware(orgAdminScopeHint(os.Stderr, profile, granted)))
		}
	}
	if root.IsSet("webhook-key") {
		opts = append(opts, option.WithWebhookKey(root.String("webhook-key")))
	}

	switch {
	case apiKeySet:
		opts = append(opts, option.WithAPIKey(apiKey))
	case authTokenSet:
		opts = append(opts, option.WithAuthToken(authToken))
	case cfg != nil && profileExplicit:
		useProfile()
	case fedAnySet:
		opt, err := resolveOAuthOption(fed)
		if err != nil {
			// TODO: fatals on OAuth resolution error via os.Exit, bypassing
			// urfave/cli's error pipeline. Fixing properly requires returning
			// ([]option.RequestOption, error) from this helper and threading
			// through the ~30 codegen-emitted action handlers.
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if opt != nil {
			opts = append(opts, opt...)
		}
	case gcAnySet:
		gcOpts, err := gc.requestOptions(context.Background())
		if err != nil {
			// TODO: same os.Exit wart as the OAuth resolution failure above.
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		opts = append(opts, gcOpts...)
		gc.noteIgnoredBaseURL(os.Stderr, extra.BaseURL)
		extra.BaseURL = ""
		customHeaders = nil
	case aw.AnySet():
		awsOpts, err := aw.requestOptions(context.Background())
		if err != nil {
			// TODO: same os.Exit wart as the OAuth resolution failure above.
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		opts = append(opts, awsOpts...)
		aw.noteIgnoredBaseURL(os.Stderr, extra.BaseURL)
		extra.BaseURL = ""
		// The AWS options already carry the workspace header.
		extra.WorkspaceID = ""
		customHeaders = nil
	case fd.AnySet():
		fdOpts, err := fd.requestOptions()
		if err != nil {
			// TODO: same os.Exit wart as the OAuth resolution failure above.
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		opts = append(opts, fdOpts...)
		fd.noteIgnoredAPIKey(os.Stderr)
		fd.noteIgnoredBaseURL(os.Stderr, extra.BaseURL)
		extra.BaseURL = ""
		customHeaders = nil
	case br.AnySet():
		brOpts, err := br.requestOptions(context.Background())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		opts = append(opts, brOpts...)
		br.noteIgnoredBaseURL(os.Stderr, extra.BaseURL)
		extra.BaseURL = ""
		customHeaders = nil
	case cfg != nil:
		useProfile()
	default:
		login := "ant auth login"
		if profileExplicit && profile != "" {
			login += " --profile " + profile
		}
		opts = append(opts, option.WithMiddleware(loginHint(os.Stderr, login)))
	}
	opts = append(opts, customHeaders...)

	// Appended last so an explicit --base-url wins over any base URL the
	// loaded config may have set.
	opts = append(opts, extra.requestOptions()...)

	// Configure max retries (SDK defaults to 2, 0 disables retry)
	if maxRetries := cmd.Int("max-retries"); maxRetries >= 0 {
		opts = append(opts, option.WithMaxRetries(int(maxRetries)))
	}

	return opts
}

// authSources names the configured credential sources, the precedence winner
// first, with no secret values. apiKeySrc / authTokenSrc are those tiers' source
// labels ("" when unset), so a piped credential isn't reported as its env var.
func authSources(apiKeySrc, authTokenSrc string, profileExplicit, federation, googleCloud, awsTier, foundryTier, bedrockTier, profileImplicit bool) []string {
	type src struct {
		on   bool
		name string
	}
	// The order of this slice MUST match the switch in getDefaultRequestOptions
	// (and credWinner in authStatus) — the first one on is reported as the
	// winner. Both orderings derive from the precedence comment block at the top
	// of getDefaultRequestOptions; if you reorder one, reorder all three.
	all := []src{
		{apiKeySrc != "", apiKeySrc},
		{authTokenSrc != "", authTokenSrc},
		{profileExplicit, "profile from --profile / ANTHROPIC_PROFILE"},
		{federation, "federation env"},
		{googleCloud, "Google Cloud (--google-cloud-* / ANTHROPIC_GOOGLE_CLOUD_*)"},
		{awsTier, "AWS (--aws-* / ANTHROPIC_AWS_*)"},
		{foundryTier, "Foundry (--foundry-* / ANTHROPIC_FOUNDRY_*)"},
		{bedrockTier, "Bedrock (--bedrock-* / ANTHROPIC_BEDROCK_*)"},
		{profileImplicit, "active profile (active_config)"},
	}
	var on []string
	for _, s := range all {
		if s.on {
			on = append(on, s.name)
		}
	}
	return on
}

// warnIfMultipleAuthSources emits a one-shot stderr notice when authSources
// returned more than one source, naming them and the precedence winner.
// hasProfile says one of them is a profile.
func warnIfMultipleAuthSources(on []string, hasProfile bool, envVar, profile string) {
	if len(on) < 2 {
		return
	}
	multiAuthWarnOnce.Do(func() {
		// envVar is "" unless the credential came from it. With nothing else
		// configured, unsetting it is all it takes to get the profile back.
		if len(on) == 2 && envVar != "" && hasProfile {
			state := "set"
			if os.Getenv(envVar) == "" {
				state = "set but empty"
			}
			fmt.Fprintf(os.Stderr,
				"Note: %s is %s in your environment and overrides profile %q. Unset it to use the profile.\n",
				envVar, state, profile)
			return
		}
		fmt.Fprintf(os.Stderr,
			"Note: multiple auth sources configured (%s); using %s per precedence. Run `ant auth status` for details.\n",
			strings.Join(on, ", "), on[0])
	})
}

// profileIsExplicit reports whether the profile is named by --profile or
// ANTHROPIC_PROFILE rather than resolved from active_config / "default".
func profileIsExplicit(cmd *cli.Command) bool {
	if cmd != nil && cmd.Root().IsSet("profile") {
		return true
	}
	_, ok := os.LookupEnv("ANTHROPIC_PROFILE")
	return ok
}

// loadProfileIfUsable returns the active profile config only when the
// profile is actually usable — i.e. its credentials are present on disk
// for user_oauth profiles. After `ant auth logout` the credentials file
// is deleted but `configs/<profile>.json` is intentionally preserved so
// workspace_id/base_url survive a re-login; this check prevents that
// stale config from claiming the profile tier of credential precedence
// and blocking the fall-through to federation env vars / tokens files.
//
// For oidc_federation profiles the on-disk config is the authoritative
// description of how to mint tokens, so we trust it as-is; the SDK
// handles runtime resolution (identity_token source, rule ID, etc.).
//
// The second return value reports whether the profile was explicitly named
// (--profile / ANTHROPIC_PROFILE) vs implicitly resolved (active_config /
// "default") — these are distinct precedence tiers.
func loadProfileIfUsable(cmd *cli.Command) (*config.Config, bool) {
	explicit := profileIsExplicit(cmd)
	profile, dir := activeProfile(cmd)
	cfg, err := config.LoadProfile(dir, profile)
	if err != nil || cfg == nil || cfg.AuthenticationInfo == nil {
		return nil, explicit
	}
	if cfg.AuthenticationInfo.Type == config.AuthenticationTypeUserOAuth {
		credsPath := cfg.AuthenticationInfo.CredentialsPath
		if credsPath == "" {
			return nil, explicit
		}
		if _, err := os.Stat(credsPath); err != nil {
			return nil, explicit
		}
		// Belt-and-suspenders: profiles written before bootstrap always wrote
		// client_id (or hand-authored ones) may omit it. Fill in the prod
		// default so the SDK's refresh path doesn't fail — but only when the
		// credentials can actually refresh: an empty client_id with no
		// refresh_token is the SDK's static-token profile (a hand-authored
		// bearer token for a gateway or proxy in front of the API), and
		// defaulting would push it onto the refresh path and break it. New
		// bootstraps always write client_id (cmd_auth.go), so this is a
		// back-compat shim. config.LoadProfile returns a fresh pointer per
		// call, so mutating the returned struct here doesn't leak across
		// callers.
		if cfg.AuthenticationInfo.UserOAuth != nil && cfg.AuthenticationInfo.UserOAuth.ClientID == "" && credentialsCanRefresh(credsPath) {
			cfg.AuthenticationInfo.UserOAuth.ClientID = oauthClientIDProd
			clientIDDefaultedOnce.Do(func() {
				fmt.Fprintln(os.Stderr,
					"Note: profile is missing client_id; defaulting to ant-cli prod client. Run `ant auth login` to persist.")
			})
		}
	}
	return cfg, explicit
}

// credentialsCanRefresh reports whether the profile's credentials file holds
// a refresh_token. Unreadable or malformed files say yes so the legacy
// defaulting path (and its clearer downstream errors) still runs.
func credentialsCanRefresh(path string) bool {
	raw, err := os.ReadFile(path)
	if err != nil {
		return true
	}
	var cred struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.Unmarshal(raw, &cred); err != nil {
		return true
	}
	return cred.RefreshToken != ""
}

// resolveOAuthOption returns request options for the federation credential
// tier. Routes through the SDK's option.WithFederationTokenProvider so the
// SDK middleware handles the jwt-bearer exchange, beta header, caching, and
// request-context cancellation.
func resolveOAuthOption(fed federation) ([]option.RequestOption, error) {
	if missing := fed.Missing(); len(missing) > 0 {
		return nil, fmt.Errorf("oauth: federation partially configured, missing: %s", strings.Join(missing, ", "))
	}
	idFunc, err := fed.IdentityTokenFunc()
	if err != nil {
		return nil, err
	}
	if idFunc == nil {
		return nil, nil
	}
	return []option.RequestOption{
		option.WithFederationTokenProvider(idFunc, option.FederationOptions{
			FederationRuleID: fed.Rule,
			OrganizationID:   fed.OrganizationID,
			ServiceAccountID: fed.ServiceAccountID,
		}),
	}, nil
}

var debugMiddlewareOption = option.WithMiddleware(
	func(r *http.Request, mn option.MiddlewareNext) (*http.Response, error) {
		logger := log.Default()

		if reqBytes, err := httputil.DumpRequest(r, true); err == nil {
			logger.Printf("Request Content:\n%s\n", reqBytes)
		}

		resp, err := mn(r)
		if err != nil {
			return resp, err
		}

		if respBytes, err := httputil.DumpResponse(resp, true); err == nil {
			logger.Printf("Response Content:\n%s\n", respBytes)
		}

		return resp, err
	},
)

// rejectWebPage fails a request for JSON that got a web page and a success status, as from a proxy.
func rejectWebPage(r *http.Request, next option.MiddlewareNext) (*http.Response, error) {
	res, err := next(r)
	if err != nil || res.StatusCode >= 400 || r.Header.Get("Accept") != "application/json" {
		return res, err
	}
	contentType := res.Header.Get("Content-Type")
	if mediaType, _, _ := mime.ParseMediaType(contentType); mediaType == "text/html" {
		res.Body.Close()
		// The SDK retries an error that comes without a response.
		return res, fmt.Errorf("The server answered with %s, not JSON. Check your proxy or base URL.", contentType)
	}
	return res, nil
}

// isInputPiped tries to check for input being piped into the CLI which tells us that we should try to read
// from stdin. This can be a bit tricky in some cases like when an stdin is connected to a pipe but nothing is
// being piped in (this may happen in some environments like Cursor's integration terminal or CI), which is
// why this function is a little more elaborate than it'd be otherwise.
func isInputPiped() bool {
	stat, err := os.Stdin.Stat()
	if err != nil {
		return false
	}

	mode := stat.Mode()

	// Regular file (redirect like < file.txt) — only if non-empty.
	//
	// Notably, on Unix the case like `< /dev/null` is handled below because `/dev/null` is not a regular
	// file. On Windows, NUL appears as a regular file with size 0, so it's also handled correctly.
	if mode.IsRegular() && stat.Size() > 0 {
		return true
	}

	// For pipes/sockets (e.g. `echo foo | stainlesscli`), use an OS-specific check to determine whether
	// data is actually available. Some environments like Cursor's integrated terminal connect stdin as a
	// pipe even when nothing is being piped.
	if mode&(os.ModeNamedPipe|os.ModeSocket) != 0 {
		// Defined in either cmdutil_unix.go or cmdutil_windows.go.
		return isPipedDataAvailableOSSpecific()
	}

	return false
}

func isTerminal(w io.Writer) bool {
	switch v := w.(type) {
	case *os.File:
		return term.IsTerminal(v.Fd())
	default:
		return false
	}
}

func streamOutput(label string, stdout *os.File, generateOutput func(w *os.File) error) error {
	// For non-tty output (probably a pipe), write directly to stdout
	if !isTerminal(stdout) {
		return streamToStdout(stdout, generateOutput)
	}

	// When streaming output on Unix-like systems, there's a special trick involving creating two socket pairs
	// that we prefer because it supports small buffer sizes which results in less pagination per buffer. The
	// constructs needed to run it don't exist on Windows builds, so we have this function broken up into
	// OS-specific files with conditional build comments. Under Windows (and in case our fancy constructs fail
	// on Unix), we fall back to using pipes (`streamToPagerWithPipe`), which are OS agnostic.
	//
	// Defined in either cmdutil_unix.go or cmdutil_windows.go.
	return streamOutputOSSpecific(label, generateOutput)
}

func streamToPagerWithPipe(label string, generateOutput func(w *os.File) error) error {
	r, w, err := os.Pipe()
	if err != nil {
		return err
	}
	defer r.Close()
	defer w.Close()

	pagerProgram := os.Getenv("PAGER")
	if pagerProgram == "" {
		pagerProgram = "less"
	}

	cmd := exec.Command(pagerProgram)
	cmd.Stdin = r
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(),
		"LESS=-X -r -P "+label,
		"MORE=-r -P "+label,
	)

	if err := cmd.Start(); err != nil {
		return streamToStdout(os.Stdout, generateOutput)
	}

	if err := r.Close(); err != nil {
		return err
	}

	return feedPager(w, generateOutput, cmd.Wait)
}

// feedPager returns once the pager has exited, so that it never shares the terminal with the user's shell.
func feedPager(input *os.File, generateOutput func(w *os.File) error, wait func() error) error {
	// Ctrl-C reaches the pager too, and some pagers, such as less, stay open.
	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, os.Interrupt)

	outputErr := make(chan error, 1)
	go func() {
		outputErr <- generateOutput(input)
		input.Close()
	}()

	waitErr := wait()
	signal.Stop(interrupts)

	select {
	case <-interrupts:
		return dieOfInterrupt()
	default:
	}

	select {
	case err := <-outputErr:
		// A failed write to the pager only means that the user quit it early.
		var pathErr *os.PathError
		if err != nil && !(errors.As(err, &pathErr) && pathErr.Path == input.Name()) {
			return err
		}
	default:
	}
	return waitErr
}

// dieOfInterrupt raises the signal again, because a shell loop around the command goes on after a mere exit code.
func dieOfInterrupt() error {
	if self, err := os.FindProcess(os.Getpid()); err == nil && self.Signal(os.Interrupt) == nil {
		time.Sleep(time.Second) // The signal arrives asynchronously.
	}
	return cli.Exit("", 130)
}

func streamToStdout(stdout *os.File, generateOutput func(w *os.File) error) error {
	signal.Ignore(syscall.SIGPIPE)
	err := generateOutput(stdout)
	if err != nil && strings.Contains(err.Error(), "broken pipe") {
		return nil
	}
	return err
}

// writeBinaryResponse writes a binary response to stdout or a file.
//
// Takes in a stdout reference so we can test this function without overriding os.Stdout in tests.
func writeBinaryResponse(response *http.Response, stdout io.Writer, outfile string) (string, error) {
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return "", err
	}
	switch outfile {
	case "-", "/dev/stdout":
		return "", writeBody(stdout, body)
	case "":
		// If output file is unspecified, then print to stdout for plain text or
		// if stdout is not a terminal:
		if !isTerminal(os.Stdout) || isUTF8TextFile(body) {
			return "", writeBody(stdout, body)
		}

		// If response has a suggested filename in the content-disposition
		// header, then use that (with an optional suffix to ensure uniqueness):
		file, err := createDownloadFile(response, body)
		if err != nil {
			return "", err
		}
		defer file.Close()
		if _, err := file.Write(body); err != nil {
			return "", err
		}
		return fmt.Sprintf("Wrote output to: %s", file.Name()), nil
	default:
		if err := os.WriteFile(outfile, body, 0644); err != nil {
			return "", err
		}
		return fmt.Sprintf("Wrote output to: %s", outfile), nil
	}
}

// Return a writable file handle to a new file, which attempts to choose a good filename
// based on the Content-Disposition header or sniffing the MIME filetype of the response.
func createDownloadFile(response *http.Response, data []byte) (*os.File, error) {
	filename := "file"
	// If the header provided an output filename, use that
	disp := response.Header.Get("Content-Disposition")
	_, params, err := mime.ParseMediaType(disp)
	if err == nil {
		if dispFilename, ok := params["filename"]; ok {
			filename = downloadFilename(dispFilename)
			// Try to create the file with exclusive flag to avoid race conditions
			file, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
			if err == nil {
				return file, nil
			}
		}
	}

	// If file already exists, create a unique filename using CreateTemp
	ext := filepath.Ext(filename)
	if ext == "" {
		ext = guessExtension(data)
	}
	base := strings.TrimSuffix(filename, ext)
	return os.CreateTemp(".", base+"-*"+ext)
}

func guessExtension(data []byte) string {
	ct := http.DetectContentType(data)

	// Prefer common extensions over obscure ones
	switch ct {
	case "application/gzip":
		return ".gz"
	case "application/pdf":
		return ".pdf"
	case "application/zip":
		return ".zip"
	case "audio/mpeg":
		return ".mp3"
	case "image/bmp":
		return ".bmp"
	case "image/gif":
		return ".gif"
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	case "video/mp4":
		return ".mp4"
	}

	exts, err := mime.ExtensionsByType(ct)
	if err == nil && len(exts) > 0 {
		return exts[0]
	} else if isUTF8TextFile(data) {
		return ".txt"
	} else {
		return ".bin"
	}
}

// shouldUseColors is the only place that decides on color. An empty variable counts as unset. FORCE_COLOR
// (https://force-color.org) outranks --color and --no-color, which outrank NO_COLOR (https://no-color.org).
// FORCE_COLOR=0 and false turn color off, as in the libraries that force-color.org lists.
func shouldUseColors(w io.Writer) bool {
	switch os.Getenv("FORCE_COLOR") {
	case "":
	case "0", "false":
		return false
	default:
		return true
	}
	if Command.IsSet("color") {
		return Command.Bool("color")
	}
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	return isTerminal(w)
}

// setLipGlossColorProfile keeps Lip Gloss, whose output goes to stdout, from deciding on color by its own rules.
func setLipGlossColorProfile() {
	profile := termenv.Ascii
	if shouldUseColors(os.Stdout) {
		profile = termenv.ColorProfile()
		// termenv finds no color support in a pipe or on a terminal it doesn't know.
		if profile == termenv.Ascii {
			profile = termenv.ANSI
		}
	}
	lipgloss.SetColorProfile(profile)
}

func formatJSON(res gjson.Result, opts ShowJSONOpts) ([]byte, error) {
	res = displayedJSON(res, opts)
	// Modeled after `jq -r` (`--raw-output`): if the result is a string, print it without JSON quotes so that
	// it's easier to pipe into other programs.
	if opts.RawOutput && res.Type == gjson.String {
		return []byte(res.Str + "\n"), nil
	}
	switch strings.ToLower(opts.Format) {
	case "pretty":
		return []byte(jsonview.RenderJSON(opts.Title, res) + "\n"), nil
	case "auto", "json":
		prettyJSON := pretty.Pretty([]byte(res.Raw))
		if opts.colors {
			return pretty.Color(prettyJSON, pretty.TerminalStyle), nil
		} else {
			return prettyJSON, nil
		}
	case "jsonl":
		// @ugly is gjson syntax for "no whitespace", so it fits on one line
		oneLineJSON := res.Get("@ugly").Raw
		if opts.colors {
			bytes := append(pretty.Color([]byte(oneLineJSON), pretty.TerminalStyle), '\n')
			return bytes, nil
		} else {
			return []byte(oneLineJSON + "\n"), nil
		}
	case "raw":
		return []byte(res.Raw + "\n"), nil
	case "yaml":
		raw := res.Raw
		if opts.isListItem {
			raw = "[" + raw + "]"
		}
		input := strings.NewReader(raw)
		var yaml strings.Builder
		if err := json2yaml.Convert(&yaml, input); err != nil {
			return nil, err
		}
		_, err := opts.Stdout.Write([]byte(yaml.String()))
		return nil, err
	default:
		return nil, fmt.Errorf("Invalid format: %s, valid formats are: %s", opts.Format, strings.Join(OutputFormats, ", "))
	}
}

const warningExploreNotSupported = "Warning: Output format 'explore' not supported for non-terminal output; falling back to 'json'\n"

// ShowJSONOpts configures how JSON output is displayed.
type ShowJSONOpts struct {
	ExplicitFormat bool      // true if the user explicitly passed --format
	Format         string    // output format (auto, explore, json, jsonl, pretty, raw, yaml)
	RawOutput      bool      // like jq -r: print strings without JSON quotes
	Stderr         io.Writer // stderr for warnings; injectable for testing; defaults to os.Stderr
	Stdout         *os.File  // stdout (or pager); injectable for testing; defaults to os.Stdout
	Title          string    // display title
	Transform      string    // GJSON path to extract before displaying

	isListItem    bool     // whether the result is one of the items of a list or a stream
	pagerTerminal *os.File // where the pager that Stdout feeds shows the output; nil without a pager
	stream        bool     // whether the items are events, which a terminal shows as they arrive
	colors        bool     // whether what shows the output gets color; decided once for all the items
	stdoutColors  bool     // the same for Stdout, which is a pipe when a pager runs
}

func (o *ShowJSONOpts) setDefaults() {
	if o.Stderr == nil {
		o.Stderr = os.Stderr
	}
	if o.Stdout == nil {
		o.Stdout = os.Stdout
	}
	o.stdoutColors = shouldUseColors(o.Stdout)
	o.colors = o.stdoutColors
	if o.pagerTerminal != nil {
		o.colors = shouldUseColors(o.pagerTerminal)
	}
}

// ShowJSON displays a single JSON result to the user.
func ShowJSON(res gjson.Result, opts ShowJSONOpts) error {
	opts.setDefaults()

	if opts.Transform != "" && !res.Get(opts.Transform).Exists() {
		return fmt.Errorf("--transform: no field %s in the reply:\n%s", opts.Transform, res.Raw)
	}

	switch strings.ToLower(opts.Format) {
	case "auto":
		autoOpts := opts
		autoOpts.Format = "json"
		return ShowJSON(res, autoOpts)
	case "explore":
		// The explorer draws on os.Stdout, even when opts.Stdout is another stream.
		if !isTerminal(opts.Stdout) || !isTerminal(os.Stdout) {
			if opts.ExplicitFormat {
				fmt.Fprint(opts.Stderr, warningExploreNotSupported)
			}
			jsonOpts := opts
			jsonOpts.Format = "json"
			return ShowJSON(res, jsonOpts)
		}
		return jsonview.ExploreJSON(opts.Title, displayedJSON(res, opts))
	default:
		bytes, err := formatJSON(res, opts)
		if err != nil {
			return err
		}

		_, err = opts.Stdout.Write(bytes)
		return err
	}
}

// Get the number of lines that would be output by writing the data to the terminal
func countTerminalLines(data []byte, terminalWidth int) int {
	return bytes.Count([]byte(wrap.String(string(data), terminalWidth)), []byte("\n"))
}

type hasRawJSON interface {
	RawJSON() string
}

func itemJSON(item any) (gjson.Result, error) {
	if hasRaw, ok := item.(hasRawJSON); ok {
		return gjson.Parse(hasRaw.RawJSON()), nil
	}
	jsonData, err := json.Marshal(item)
	if err != nil {
		return gjson.Result{}, err
	}
	return gjson.ParseBytes(jsonData), nil
}

// ShowJSONIterator displays an iterator of values to the user. Use itemsToDisplay = -1 for no limit.
func ShowJSONIterator[T any](iter jsonview.Iterator[T], itemsToDisplay int64, opts ShowJSONOpts) error {
	opts.setDefaults()

	if opts.Format == "explore" {
		// The explorer waits for a screenful of items, so a stream opens it only on request.
		if isTerminal(opts.Stdout) && (opts.ExplicitFormat || !opts.stream) {
			return jsonview.ExploreJSONStream[safeItem](opts.Title, &safeIterator[T]{Iterator: iter})
		}
		if opts.ExplicitFormat {
			fmt.Fprint(opts.Stderr, warningExploreNotSupported)
		}
		opts.Format = "json"
	}

	terminalWidth, terminalHeight, err := term.GetSize(os.Stdout.Fd())
	if err != nil {
		terminalWidth = 100
		terminalHeight = 40
	}

	// Decide whether or not to use a pager based on whether it's a short output or a long output
	usePager := false
	isEmpty := true
	opts.isListItem = true
	output := []byte{}
	numberOfNewlines := 0
	// Passing each item to itemJSON by value would copy it to the heap, so every item reuses one variable
	var item T
	// -1 is used to signal no limit of items to display
	for itemsToDisplay != 0 && iter.Next() {
		item = iter.Current()
		obj, err := itemJSON(&item)
		if err != nil {
			return err
		}
		json, err := formatJSON(obj, opts)
		if err != nil {
			return err
		}

		output = append(output, json...)
		isEmpty = false
		itemsToDisplay -= 1
		numberOfNewlines += countTerminalLines(json, terminalWidth)

		if opts.stream && isTerminal(opts.Stdout) {
			if _, err := opts.Stdout.Write(output); err != nil {
				return err
			}
			output = nil
			continue
		}

		// If the output won't fit in the terminal window, stream it to a pager. Other output has no window to fill, so
		// it streams from the first item, and the reader of a slow stream gets each item as it arrives.
		if !isTerminal(opts.Stdout) || numberOfNewlines >= terminalHeight-3 {
			usePager = true
			break
		}
	}

	if !usePager {
		// --raw-output prints plain lines, so there an empty list is no line at all.
		if isEmpty && iter.Err() == nil && strings.EqualFold(opts.Format, "yaml") && !opts.RawOutput {
			output = []byte("[]\n")
		}
		_, err := opts.Stdout.Write(output)
		if err != nil {
			return err
		}

		return iter.Err()
	}

	return streamOutput(opts.Title, opts.Stdout, func(pager *os.File) error {
		_, err := pager.Write(output)
		if err != nil {
			return err
		}

		pagerOpts := opts
		pagerOpts.Stdout = pager
		pagerOpts.pagerTerminal = opts.Stdout
		pagerOpts.setDefaults()

		for itemsToDisplay != 0 && iter.Next() {
			item = iter.Current()
			obj, err := itemJSON(&item)
			if err != nil {
				return err
			}
			json, err := formatJSON(obj, pagerOpts)
			if err != nil {
				return err
			}
			if _, err := pager.Write(json); err != nil {
				return err
			}
			itemsToDisplay -= 1
		}
		return iter.Err()
	})
}
