// Command pulumi-resource-sensu is the Pulumi provider for Sensu Go.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/karlvr/pulumi-sensu/provider"
)

func main() {
	p, err := provider.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", err)
		os.Exit(1)
	}
	if err := p.Run(context.Background(), provider.Name, provider.Version); err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", err)
		os.Exit(1)
	}
}
