package job

import (
	"strings"
)

type FilterGraph struct {
	Nodes []GraphNode `json:"nodes"`
	Edges []GraphEdge `json:"edges"`
}

type GraphNode struct {
	ID     string            `json:"id"`
	Name   string            `json:"name"`
	Params map[string]string `json:"params"`
	X      int               `json:"x"`
	Y      int               `json:"y"`
}

type GraphEdge struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// GraphFilter 把节点和连线收成 -vf 或 -filter_complex。
func GraphFilter(g FilterGraph) (vf string, complex string) {
	if len(g.Nodes) == 0 {
		return "", ""
	}
	if linearGraph(g) {
		steps := make([]FilterStep, 0, len(g.Nodes))
		for _, id := range graphOrder(g) {
			n := nodeByID(g, id)
			if n == nil || n.Name == "" || n.Name == "in" || n.Name == "out" {
				continue
			}
			steps = append(steps, FilterStep{Name: n.Name, Params: n.Params})
		}
		return FilterChain(steps), ""
	}
	var parts []string
	for _, n := range g.Nodes {
		if n.Name == "" || n.Name == "in" || n.Name == "out" {
			continue
		}
		in := graphInputs(g, n.ID)
		out := n.ID
		labelIn := "[0:v]"
		if len(in) > 0 {
			labelIn = "[" + strings.Join(in, "][") + "]"
		}
		parts = append(parts, labelIn+filterExpr(n)+"["+out+"]")
	}
	last := lastFilterNode(g)
	if last != "" {
		parts = append(parts, "["+last+"]null[vout]")
	}
	return "", strings.Join(parts, ";")
}

func filterExpr(n GraphNode) string {
	return FilterChain([]FilterStep{{Name: n.Name, Params: n.Params}})
}

func linearGraph(g FilterGraph) bool {
	if len(g.Edges) == 0 {
		return true
	}
	inCount := map[string]int{}
	outCount := map[string]int{}
	for _, e := range g.Edges {
		outCount[e.From]++
		inCount[e.To]++
		if inCount[e.To] > 1 || outCount[e.From] > 1 {
			return false
		}
	}
	return true
}

func graphOrder(g FilterGraph) []string {
	if len(g.Edges) == 0 {
		ids := make([]string, 0, len(g.Nodes))
		for _, n := range g.Nodes {
			ids = append(ids, n.ID)
		}
		return ids
	}
	next := map[string]string{}
	incoming := map[string]int{}
	for _, e := range g.Edges {
		next[e.From] = e.To
		incoming[e.To]++
	}
	start := ""
	for _, n := range g.Nodes {
		if incoming[n.ID] == 0 {
			start = n.ID
			break
		}
	}
	var order []string
	seen := map[string]bool{}
	for start != "" && !seen[start] {
		order = append(order, start)
		seen[start] = true
		start = next[start]
	}
	return order
}

func nodeByID(g FilterGraph, id string) *GraphNode {
	for i := range g.Nodes {
		if g.Nodes[i].ID == id {
			return &g.Nodes[i]
		}
	}
	return nil
}

func graphInputs(g FilterGraph, id string) []string {
	var in []string
	for _, e := range g.Edges {
		if e.To == id {
			in = append(in, e.From)
		}
	}
	return in
}

func lastFilterNode(g FilterGraph) string {
	order := graphOrder(g)
	for i := len(order) - 1; i >= 0; i-- {
		n := nodeByID(g, order[i])
		if n != nil && n.Name != "in" && n.Name != "out" {
			return n.ID
		}
	}
	if len(g.Nodes) > 0 {
		return g.Nodes[len(g.Nodes)-1].ID
	}
	return ""
}

func applyGraph(p *Plan, g FilterGraph) {
	vf, complex := GraphFilter(g)
	if vf == "" && complex == "" {
		return
	}
	if len(p.Steps) == 0 {
		return
	}
	args := p.Steps[len(p.Steps)-1].Args
	if vf != "" {
		args = replaceOrAppend(args, "-vf", vf)
	}
	if complex != "" {
		args = replaceOrAppend(args, "-filter_complex", complex)
		args = replaceOrAppend(args, "-map", "[vout]")
	}
	p.Steps[len(p.Steps)-1].Args = args
	p.Note = strings.TrimSpace(p.Note + "；已应用滤镜图")
}

func replaceOrAppend(args []string, flag, value string) []string {
	for i := 0; i < len(args)-1; i++ {
		if args[i] == flag {
			args[i+1] = value
			return args
		}
	}
	if len(args) == 0 {
		return []string{flag, value}
	}
	out := append([]string{}, args[:len(args)-1]...)
	out = append(out, flag, value, args[len(args)-1])
	return out
}

func graphSummary(g FilterGraph) string {
	vf, complex := GraphFilter(g)
	if vf != "" {
		return vf
	}
	return complex
}
