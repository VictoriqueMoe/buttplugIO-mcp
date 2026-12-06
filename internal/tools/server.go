package tools

import (
	"fmt"
	"time"

	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hook"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hub"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type (
	toolkit struct {
		hub   *hub.Hub
		hooks *hook.Manager
	}
)

func New(h *hub.Hub, hooks *hook.Manager) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "buttplug-mcp", Version: "v1.0.0"}, nil)
	kit := toolkit{hub: h, hooks: hooks}

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_toys",
		Description: "Lists the toys connected to Intiface, with every motor, axis and sensor, their feature numbers and their ranges. Call this first to learn what each toy can do.",
	}, kit.list)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "find_toys",
		Description: "Scans for toys for the given number of seconds and returns every toy connected by the end. With a name, waits up to that long for that one toy instead.",
	}, kit.find)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "drive",
		Description: "Runs a motion at a strength from 0 to 1, on every motor of the toy that can make it or on one motor. Optionally stops after a number of seconds.",
	}, kit.drive)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "step",
		Description: "Sets one motor to one of its own steps, between the lowest and highest that list_toys gives. Step 0 turns it off. Optionally stops after a number of seconds.",
	}, kit.step)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "glide",
		Description: "Moves a stroker's axis to a position from 0 to 1, or to one of its own steps, taking the given number of milliseconds, within the fastest and slowest that list_toys gives.",
	}, kit.glide)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "pattern",
		Description: "Plays a list of beats, each a strength from 0 to 1 held for some milliseconds, repeated a number of times, then stops. Good for rhythms, heartbeats or Morse code. Beats shorter than the toy's pace_ms from list_toys blur together, because Intiface leaves at least that gap between commands.",
	}, kit.pattern)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "read",
		Description: "Takes one reading from a sensor that list_toys marks readable.",
	}, kit.read)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "battery",
		Description: "Gives a toy's battery level, as a percentage.",
	}, kit.battery)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "watch",
		Description: "Collects a live sensor's readings for the given number of seconds, each with the milliseconds since the watch began. Works on sensors that list_toys marks live.",
	}, kit.watch)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "react",
		Description: "Used by this plugin's own Claude Code hooks to buzz the toys when Claude finishes or needs the user. Never call it yourself.",
	}, kit.react)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "halt",
		Description: "Stops every toy, one toy, or one feature of a toy. Kind movement stops only motors and axes, and kind sensing stops only live sensors.",
	}, kit.halt)

	return server
}

func said(format string, args ...any) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf(format, args...)}}}
}

func duration(seconds float64) time.Duration {
	return time.Duration(seconds * float64(time.Second))
}
