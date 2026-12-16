refactor(apply): read and write files through the internal file system module

`ant apply` now leaves out files whose names have control or text-direction characters, such as the `Icon\r` that macOS leaves in folders. A skill URL now fails if its repository has more than 100,000 files and directories, or, on macOS and Windows, two files whose names differ only in case.
