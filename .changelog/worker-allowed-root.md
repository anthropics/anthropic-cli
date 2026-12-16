feat(worker): add `--allowed-root` to `ant beta:worker poll` and `run`

The `read`, `write`, `edit`, `glob` and `grep` tools can use each directory named with the flag, as well as `--workdir` and the session's memory stores. Pass an absolute path, and repeat the flag for more directories. A path that leads out of these directories, through `..` or a symlink, is still refused. Without the flag nothing changes.
