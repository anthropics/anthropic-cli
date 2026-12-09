fix(auth): keep the login's saved details on token refresh

This includes fields that other programs saved, which `ant auth print-credentials` now prints too.
