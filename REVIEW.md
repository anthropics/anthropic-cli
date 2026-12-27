# Review instructions

## Report these as Important, as well as functional bugs

- A violation of this repository's `CLAUDE.md`. Quote the rule
- A new public name, parameter or option that the PR description does not list
- A new hand-written public name, parameter or option with a word in the wrong
  case, unless it overrides or implements an existing one, or is the same option
  on another client. In PascalCase and camelCase:
  - An initialism must be in capitals (`APIKey`, `UserID`), unless it starts a camelCase name
  - A product name that isn't an initialism must keep its capitals (`GitLab`)
- A behavior change that still applies with the PR's feature switched off
- A client-side copy of validation that the API does
- A new runtime check of an API response, including a model's tool input, or a
  new runtime type check of input the caller's types cover, even in a language
  that doesn't enforce them, where the code could go on without it. A clearer
  error for a value that would fail anyway isn't a reason, and neither is being
  more idiomatic or more robust. This rule doesn't cover a null check on an
  optional value, a value that decides a security or permission question, a tool
  runner parsing a model's tool input into the tool's declared type, or reading
  into an error body that may not be an object, where that read would otherwise
  throw, though the fields it reads still pass through as-is
- Code that validates, reorders, defaults or drops part of a request the caller
  built
- Code that fails on an enum member, union variant or field this version does
  not know
- A fix made to one copy of logic that exists more than once
- A behavior change with no test that fails before it and passes after
- A hand-written list of fields, variants or names that generated code also
  carries, where a missed member would cause a bug, with no tripwire test
- A comment that restates the code, or that runs past three lines on a symbol
  that is not public

## Don't report these

- A missing runtime check of an API response, a missing runtime type check of
  input the caller's types cover, or missing client-side validation. Don't
  suggest one as an idiom or for robustness. The exceptions are a value that
  decides a security or permission question, and reading into an error body that
  may not be an object, where that read would otherwise throw, though the fields
  it reads still pass through as-is
- What an application can do to its own process, credentials or telemetry

## This repository's own rules

The generator writes the rest of this file. Rules for reviewing this
repository's hand-written code go in this section, and a change anywhere else in
the file belongs in the generator.

### Report these as Important, as well as functional bugs

- A new or changed global flag whose tests do not set it both before and after
  the subcommand
- A constant field such as `Type` set on a Go SDK param struct, when the SDK's
  doc comment says the field can be elided
- A new prompt, full-screen view or browser launch with no route for a script: a
  flag that skips it, or an error that names the alternative
- Text from an agent session's events, an input file or any API field, not only
  a name, printed to the terminal without the `termsafe` package,
  `render.Escape`, `timeline.Sanitize` or `%q`. Escaping for display is not a
  runtime check of the value
- A file added to `unescapedOutputFiles` in `internal/termsafe/termsafe_test.go`
- A new request header that carries a credential and is not in
  `sensitiveHeaders` in `internal/debugmiddleware`, which `--debug` otherwise
  logs in full
- A change to the credential order in `getDefaultRequestOptions` that
  `warnIfMultipleAuthSources` and `credWinner` in `authStatus` do not also make

### Don't report these

- A credential value printed by `ant auth print-credentials`
- A flag read on the command that declares it, such as `--workspace-id` on
  `ant auth login`
- `os.Exit` after a failed credential step in `getDefaultRequestOptions`, whose
  signature has no error to return
- No `t.Parallel()` in a test that uses `t.Setenv` or the package-level
  `Command`
- `net/http` requests to the OAuth token endpoint through
  `config.NewTokenHTTPClient()`
- Control characters in a returned error, which `cmd/ant/main.go`
  escapes when it prints the error
- A `bump go sdk` line under Chores in `CHANGELOG.md`
