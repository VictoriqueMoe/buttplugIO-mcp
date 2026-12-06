package tools

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type (
	findInput struct {
		Seconds float64 `json:"seconds" jsonschema:"how many seconds to scan or wait"`
		Name    string  `json:"name,omitzero" jsonschema:"a toy's model or nickname to wait for; leave out to return every toy found"`
	}
)

func (k toolkit) find(ctx context.Context, _ *mcp.CallToolRequest, in findInput) (*mcp.CallToolResult, Listing, error) {
	ctx, cancel := context.WithTimeout(ctx, duration(in.Seconds))
	defer cancel()

	if in.Name != "" {
		found, err := k.hub.Await(ctx, in.Name)
		if err != nil {
			return nil, Listing{}, err
		}

		return nil, Listing{Toys: []ToyInfo{describe(found)}}, nil
	}

	session, err := k.hub.Session(ctx)
	if err != nil {
		return nil, Listing{}, err
	}

	listing := Listing{Toys: []ToyInfo{}}
	for found, err := range session.Discover(ctx) {
		if err != nil {
			return nil, Listing{}, err
		}

		listing.Toys = append(listing.Toys, describe(found))
	}

	return nil, listing, nil
}
