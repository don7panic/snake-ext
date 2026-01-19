// Package visualizer provides tools to generate visual representations (Graphviz, Mermaid)
// of the snake engine task graph.
package visualizer

import (
	"fmt"
	"os"
	"strings"

	"github.com/don7panic/snake"
)

// RenderGraphviz generates a Graphviz DOT digraph from the engine's task graph
func RenderGraphviz(e *snake.Engine) string {
	var sb strings.Builder
	sb.WriteString("digraph G {\n")
	sb.WriteString("    rankdir=TB;\n")
	sb.WriteString("    node [shape=box, style=rounded];\n")

	tasks := e.Tasks()
	for _, task := range tasks {
		nodeID := quote(task.ID())
		sb.WriteString(fmt.Sprintf("    %s [label=\"%s\"];\n", nodeID, task.ID()))

		for _, depID := range task.Dependencies() {
			depNodeID := quote(depID)
			sb.WriteString(fmt.Sprintf("    %s -> %s;\n", depNodeID, nodeID))
		}
	}

	sb.WriteString("}\n")
	return sb.String()
}

func quote(s string) string {
	return fmt.Sprintf("\"%s\"", s)
}

// SaveGraphviz generates the Graphviz graph and saves it to a file
func SaveGraphviz(e *snake.Engine, filename string) error {
	content := RenderGraphviz(e)
	return os.WriteFile(filename, []byte(content), 0644)
}
