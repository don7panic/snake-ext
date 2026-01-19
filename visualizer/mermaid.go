package visualizer

import (
	"fmt"
	"os"
	"strings"

	"github.com/don7panic/snake"
)

// Option is a function that configures the visualization
type Option func(*config)

type config struct {
	orientation string
}

// WithOrientation sets the orientation of the graph (e.g. "TD", "LR")
func WithOrientation(orientation string) Option {
	return func(c *config) {
		c.orientation = orientation
	}
}

// RenderMermaid generates a Mermaid flowchart from the engine's task graph
// Default orientation is Top-Down (TD)
func RenderMermaid(e *snake.Engine, opts ...Option) string {
	cfg := &config{
		orientation: "TD",
	}
	for _, opt := range opts {
		opt(cfg)
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("graph %s\n", cfg.orientation))

	tasks := e.Tasks()
	for _, task := range tasks {
		// sanitize task ID for mermaid node
		nodeID := sanitize(task.ID())
		sb.WriteString(fmt.Sprintf("    %s[\"%s\"]\n", nodeID, task.ID()))

		for _, depID := range task.Dependencies() {
			depNodeID := sanitize(depID)
			sb.WriteString(fmt.Sprintf("    %s --> %s\n", depNodeID, nodeID))
		}
	}

	return sb.String()
}

func sanitize(s string) string {
	// Simple sanitization to ensure valid mermaid node IDs
	// Replace invalid characters with underscore
	return strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			return r
		}
		return '_'
	}, s)
}

// SaveMermaid generates the Mermaid graph and saves it to a file
func SaveMermaid(e *snake.Engine, filename string, opts ...Option) error {
	content := RenderMermaid(e, opts...)
	return ioutilWriteFile(filename, []byte(content), 0644)
}

// ioutilWriteFile is a helper to allow using io/ioutil or os.WriteFile depending on go version
// We use a simple wrapper here since we are in a visualizer package
func ioutilWriteFile(filename string, data []byte, perm uint32) error {
	// Using os package directly as it is standard in modern Go
	// but avoiding direct import in the function signature to keep it clean
	// We need to import "os"
	return os.WriteFile(filename, data, os.FileMode(perm))
}
