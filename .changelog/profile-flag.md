fix(auth): use the profile named by --profile when ANTHROPIC_API_KEY or ANTHROPIC_AUTH_TOKEN is set

The variables are no longer used at all when you pass `--profile`, so a profile that doesn't exist or is logged out fails instead of signing in with the variable. A logged-out profile doesn't fall back to federation or a cloud platform either, and an `Authorization` or `x-api-key` line in `ANTHROPIC_CUSTOM_HEADERS` doesn't replace the profile's token. Without the flag, the variables still win over a profile named by `ANTHROPIC_PROFILE` and over the active profile.

A profile named by `--profile` also no longer sends its token to the host in `ANTHROPIC_BASE_URL`. Requests go to `--base-url`, then the profile's `base_url`, then `https://api.anthropic.com`. If a profile needs another host, save it with `ant --profile <name> profile set base_url <url>`.
