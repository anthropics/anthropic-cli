fix(auth): say that a profile doesn't exist instead of sending the request without a credential

This applies to a profile named by `--profile` or `ANTHROPIC_PROFILE`. A request with a missing profile also no longer signs in with federation or cloud platform settings instead.
