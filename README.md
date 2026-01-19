# Snake Extensions

This repository contains extensions for the Snake framework.

## Prometheus Middleware

The `prometheus` package provides a middleware for collecting metrics about Snake tasks.

### Installation

```bash
go get github.com/don7panic/snake-ext
```

### Usage

```go
package main

import (
	"context"
	"net/http"

	"github.com/don7panic/snake"
	"github.com/don7panic/snake-ext/middleware"
	prom "github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	// Create a new engine with the Prometheus middleware
	e := snake.NewEngine()
	e.Use(middleware.Middleware())

	// Register tasks...
	
	// Expose metrics
	http.Handle("/metrics", prom.Handler())
	go http.ListenAndServe(":8080", nil)

	// Run engine...
    // e.Execute(context.Background(), nil)
}
```

### Metrics

- `snake_task_duration_seconds` (Histogram): Duration of snake tasks execution
- `snake_task_inflight` (Gauge): Number of inflight snake tasks

Both metrics are labeled with `task_id`. The duration metric also has a `status` label ("success" or "error").

## Logger Adapters

This module provides adapters for popular logging libraries to work with the Snake framework.

### Logrus Adapter

Use `logrus` as the logger for Snake:

```go
import (
	"github.com/don7panic/snake"
	"github.com/don7panic/snake-ext/logger"
	"github.com/sirupsen/logrus"
)

func main() {
	// Use default logrus logger
	snake.WithLogger(logger.NewLogrus(nil))
	
	// Or use a custom logrus instance
	log := logrus.New()
	log.SetLevel(logrus.DebugLevel)
	snake.WithLogger(logger.NewLogrus(log))
}
```

### Zap Adapter

Use `zap` as the logger for Snake:

```go
import (
	"github.com/don7panic/snake"
	"github.com/don7panic/snake-ext/logger"
	"go.uber.org/zap"
)

func main() {
	// Create a zap logger
	log, _ := zap.NewProduction()
	defer log.Sync()
	
	// Use it with Snake
	snake.WithLogger(logger.NewZap(log))
}
```

## Visualizer

This module provides tools to visualize your Snake task dependency graph.

### Mermaid

Generate a [Mermaid](https://mermaid.live/) flowchart:

```go
import (
	"fmt"
	"github.com/don7panic/snake"
	"github.com/don7panic/snake-ext/visualizer"
)

func main() {
    e := snake.NewEngine()
    // ... register tasks ...
    
    // Generate Mermaid code (Default is Top-Down)
    mermaidCode := visualizer.RenderMermaid(e)
    fmt.Println(mermaidCode)
    
    // Or specify orientation (e.g. Left-Right)
    lrMermaidCode := visualizer.RenderMermaid(e, visualizer.WithOrientation("LR"))
    fmt.Println(lrMermaidCode)

    // Save to file
    if err := visualizer.SaveMermaid(e, "graph.mermaid"); err != nil {
        panic(err)
    }
}
```

### Graphviz

Generate a [Graphviz](https://graphviz.org/) DOT file:

```go
import (
	"fmt"
	"github.com/don7panic/snake"
	"github.com/don7panic/snake-ext/visualizer"
)

func main() {
    e := snake.NewEngine()
    // ... register tasks ...
    
    // Generate Graphviz DOT code
    dotCode := visualizer.RenderGraphviz(e)
    fmt.Println(dotCode)

    // Save to file
    if err := visualizer.SaveGraphviz(e, "graph.dot"); err != nil {
        panic(err)
    }
}
```
