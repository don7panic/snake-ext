package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/don7panic/snake"
	"github.com/don7panic/snake-ext/visualizer"
)

func main() {
	runExample("Simple DAG", simpleDAG)
	runExample("Diamond DAG", diamondDAG)
	runExample("Complex Fan-Out/Fan-In", complexFanOutIn)
}

func runExample(name string, builder func() *snake.Engine) {
	fmt.Printf("\n========== %s ==========\n", name)
	e := builder()
	if err := e.Build(); err != nil {
		panic(err)
	}

	fmt.Println("\n[Mermaid TD]")
	fmt.Println(visualizer.RenderMermaid(e))

	fmt.Println("\n[Graphviz]")
	fmt.Println(visualizer.RenderGraphviz(e))

	// Save to file
	if err := visualizer.SaveMermaid(e, fmt.Sprintf("%s.mermaid", normalize(name))); err != nil {
		fmt.Printf("Failed to save mermaid: %v\n", err)
	}
	if err := visualizer.SaveGraphviz(e, fmt.Sprintf("%s.dot", normalize(name))); err != nil {
		fmt.Printf("Failed to save graphviz: %v\n", err)
	}
}

func normalize(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, " ", "_"), "/", "_")
}

func simpleDAG() *snake.Engine {
	e := snake.NewEngine()
	t1 := snake.NewTask("task1", noOpHandler)
	t2 := snake.NewTask("task2", noOpHandler, snake.WithDependsOn(t1))
	t3 := snake.NewTask("task3", noOpHandler, snake.WithDependsOn(t1))
	t4 := snake.NewTask("task4", noOpHandler, snake.WithDependsOn(t2, t3))
	e.Register(t1, t2, t3, t4)
	return e
}

func diamondDAG() *snake.Engine {
	//    A
	//   / \
	//  B   C
	//   \ /
	//    D
	e := snake.NewEngine()
	a := snake.NewTask("A", noOpHandler)
	b := snake.NewTask("B", noOpHandler, snake.WithDependsOn(a))
	c := snake.NewTask("C", noOpHandler, snake.WithDependsOn(a))
	d := snake.NewTask("D", noOpHandler, snake.WithDependsOn(b, c))
	e.Register(a, b, c, d)
	return e
}

func complexFanOutIn() *snake.Engine {
	//      Start
	//     /  |  \
	//   P1   P2  P3
	//    \   |   /
	//     Process
	//      /   \
	//    S1    S2
	//     \    /
	//      End
	e := snake.NewEngine()
	start := snake.NewTask("Start", noOpHandler)

	p1 := snake.NewTask("Prep1", noOpHandler, snake.WithDependsOn(start))
	p2 := snake.NewTask("Prep2", noOpHandler, snake.WithDependsOn(start))
	p3 := snake.NewTask("Prep3", noOpHandler, snake.WithDependsOn(start))

	process := snake.NewTask("Process", noOpHandler, snake.WithDependsOn(p1, p2, p3))

	s1 := snake.NewTask("Save_DB", noOpHandler, snake.WithDependsOn(process))
	s2 := snake.NewTask("Save_Cache", noOpHandler, snake.WithDependsOn(process))

	end := snake.NewTask("End", noOpHandler, snake.WithDependsOn(s1, s2))

	e.Register(start, p1, p2, p3, process, s1, s2, end)
	return e
}

func noOpHandler(c context.Context, ctx *snake.Context) error {
	time.Sleep(10 * time.Millisecond)
	return nil
}
