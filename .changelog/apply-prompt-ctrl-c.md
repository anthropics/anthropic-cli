fix(apply): end at a yes/no prompt on Ctrl-C

`ant apply` ignored Ctrl-C and SIGTERM while it waited for an answer. It now prints `Aborted.` and exits with code 130.
