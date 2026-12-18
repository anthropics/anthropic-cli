chore(internal): read credential files through the internal file system module

A profile whose credentials file can't be reached, for example because its folder can't be entered, is no longer skipped: commands that use it fail.
