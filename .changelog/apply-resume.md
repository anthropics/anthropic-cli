fix(apply): finish and record the change in progress on Ctrl-C

Running `ant apply` again used to send an interrupted create a second time, which could create a duplicate. Press Ctrl-C a second time to stop at once.
