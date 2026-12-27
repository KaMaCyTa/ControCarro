//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package pathfinding

import "container/heap"

type Node struct{ X, Y, Z int32 }

type openEntry struct {
	node    Node
	g, h, f int
	order   int
}

type openQueue []openEntry

func (q openQueue) Len() int { return len(q) }
func (q openQueue) Less(i, j int) bool {
	if q[i].f != q[j].f {
		return q[i].f < q[j].f
	}
	if q[i].h != q[j].h {
		return q[i].h < q[j].h
	}
	return q[i].order < q[j].order
}
func (q openQueue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *openQueue) Push(x any)   { *q = append(*q, x.(openEntry)) }
func (q *openQueue) Pop() any {
	old := *q
	last := old[len(old)-1]
	*q = old[:len(old)-1]
	return last
}

func heuristic(n Node, gx, gz int32) int {
	dx, dz := int(abs(n.X-gx)), int(abs(n.Z-gz))
	if dx > dz {
		return 10*dx + 4*dz
	}
	return 10*dz + 4*dx
}

func Find(origin Node, gx, gz int32, limit int, neighbor func(from Node, dx, dz int32) (Node, bool)) []Node {
	if origin.X == gx && origin.Z == gz {
		return nil
	}
	if limit <= 0 || neighbor == nil {
		return nil
	}
	best, bestH, bestG := origin, heuristic(origin, gx, gz), 0
	parents := map[Node]Node{origin: origin}
	costs := map[Node]int{origin: 0}
	queue := openQueue{{node: origin, h: bestH, f: bestH}}
	heap.Init(&queue)
	order := 0
	steps := [8][2]int32{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, 1}, {1, -1}, {-1, -1}}
	for visited := 0; len(queue) > 0 && visited < limit; {
		current := heap.Pop(&queue).(openEntry)
		if g, ok := costs[current.node]; !ok || current.g != g {
			continue
		}
		visited++
		if current.h < bestH || (current.h == bestH && current.g < bestG) {
			best, bestH, bestG = current.node, current.h, current.g
		}
		if current.node.X == gx && current.node.Z == gz {
			best = current.node
			break
		}
		for _, direction := range steps {
			dx, dz := direction[0], direction[1]
			if abs(current.node.X+dx-origin.X) > 12 || abs(current.node.Z+dz-origin.Z) > 12 {
				continue
			}
			next, ok := neighbor(current.node, dx, dz)
			if !ok {
				continue
			}
			moveCost := 10
			if dx != 0 && dz != 0 {
				moveCost = 14
			}
			if dy := next.Y - current.node.Y; dy > 0 {
				moveCost += int(dy) * 6
			} else if dy < 0 {
				moveCost += int(-dy) * 2
			}
			g := current.g + moveCost
			if old, seen := costs[next]; seen && old <= g {
				continue
			}
			costs[next] = g
			parents[next] = current.node
			h := heuristic(next, gx, gz)
			order++
			heap.Push(&queue, openEntry{node: next, g: g, h: h, f: g + h, order: order})
		}
	}
	if best == origin {
		return nil
	}
	var reversed []Node
	for node := best; node != origin; node = parents[node] {
		reversed = append(reversed, node)
		if len(reversed) > limit {
			return nil
		}
	}
	path := make([]Node, len(reversed))
	for i := range reversed {
		path[i] = reversed[len(reversed)-1-i]
	}
	return path
}

func abs(x int32) int32 {
	if x < 0 {
		return -x
	}
	return x
}
