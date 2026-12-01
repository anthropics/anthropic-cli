feat(worker): add `--max-concurrent-calls` to `ant beta:worker poll` and `run`

With a value above 1, or a negative value for no limit, the tool calls of different session threads run in parallel. Calls still run one at a time by default.
