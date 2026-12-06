---
name: buzz
description: Buzz every connected toy for a moment
disable-model-invocation: true
argument-hint: "[strength 0 to 1] [seconds]"
---

Buzz every connected toy. The strength is the first argument in $ARGUMENTS, from 0 to 1, or 0.5 if none is given. The length is the second argument in seconds, or 3 if none is given.

Call `list_toys`. For each toy, call `drive` once for each motion its motors make among Vibrate, Rotate, Oscillate and Constrict, with that strength and that many seconds. Then say in one line which toys are buzzing.
