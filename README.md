# buttplug-mcp

A Claude Code plugin that gives Claude control of your sex toys. Claude can find, drive and stop every toy [Intiface Central](https://intiface.com/central/) supports, and your toys buzz when Claude finishes, when it needs you, and harder every time it says "You're absolutely right".

Built on [buttplug-go](https://github.com/VictoriqueMoe/buttplug-go).

## Install

Start Intiface Central with its engine running, then in Claude Code run

```
/plugin install buttplug --marketplace VictoriqueMoe/buttplugIO-mcp
```

### Claude desktop app

For chat in the Claude desktop app on Windows or macOS, download `buttplug.mcpb` from the [latest release](https://github.com/VictoriqueMoe/buttplugIO-mcp/releases/latest) and open it to install the extension. Chat gets every toy tool, but not the buzzes, because chat has no hooks.

## Use

Ask Claude in plain words, like "what toys do I have?", "vibrate the Lush at half strength for ten seconds" or "play a heartbeat".

| Command                               | What it does                                |
|---------------------------------------|---------------------------------------------|
| `/buttplug:toys`                      | Shows your toys, scanning if none are found |
| `/buttplug:buzz [strength] [seconds]` | Buzzes every toy                            |
| `/buttplug:stop`                      | Stops every toy                             |

## Buzzes

| When                           | What happens                         |
|--------------------------------|--------------------------------------|
| Claude finishes                | One buzz                             |
| Claude needs you               | Two buzzes                           |
| Claude says "absolutely right" | One buzz, stronger than the last one |

Strokers stroke instead. If Claude is driving a toy when a buzz comes, the toy goes back to what Claude set afterwards.

## Settings

Change these in `/config`, or with `claude plugin configure buttplug`, then run `/reload-plugins`.

| Setting                    | Default  | What it does                                          |
|----------------------------|----------|-------------------------------------------------------|
| Buzz when Claude finishes  | On       | One buzz when Claude finishes                         |
| Buzz when Claude needs you | On       | Two buzzes when Claude needs you                      |
| Buzz strength              | 0.5      | How strong each buzz is, from 0 to 1                  |
| Buzz length                | 1 second | How long each buzz lasts                              |
| Absolutely right climb     | 0.1      | Strength added each time Claude says absolutely right |

## Several Claude windows

Intiface only takes one connection, so the first Claude window holds it and the others share it. If that window closes, the toys stop and the next window to use them takes over.

## Safety

The plugin only listens on your own computer and turns away requests from web pages.

## Licence

[MIT](LICENSE)
