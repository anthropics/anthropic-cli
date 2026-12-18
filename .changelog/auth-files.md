fix(auth): refuse a credentials file that other users can read

`ant auth status` and `ant auth print-credentials` now refuse a credentials file that its group or other users can access, or that another user owns. To fix it, run `chmod 600` on the file.
