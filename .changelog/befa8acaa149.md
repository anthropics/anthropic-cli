fix(client): keep nested piped fields and let flags override them

A field inside a piped object is now sent even when it has no flag, so a misspelled or read-only field can return a 400. A flag such as --output-config.effort replaces that field of the piped object, and --output-config replaces the whole object.
