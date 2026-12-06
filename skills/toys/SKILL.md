---
name: toys
description: Show the toys connected to Intiface and what each one can do
disable-model-invocation: true
---

Call the `list_toys` tool. If it returns no toys, call `find_toys` with 10 seconds to scan for them.

Then list each toy by its nickname, or its model if it has none, with what it can do in plain words: which motions its motors make, whether it can stroke, and which sensors it has.
