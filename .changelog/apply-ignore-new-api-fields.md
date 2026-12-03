fix(apply): don't report a new top-level API field as a change made outside this config

`ant apply` refused to run without `--force` when the API started returning a new top-level field for a deployment, environment, vault or memory store. This happened once its `updated_at` had moved, as when a deployment is paused, and at once if its `claude-lock.json` entry was written before 2.7.0. A field that neither your version of `ant` nor your file has, and that wasn't there when `ant` last created or updated the resource, is now left out of the check.
