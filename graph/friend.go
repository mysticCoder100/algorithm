package graph

import (
	"fmt"
	"slices"
)

type Vertex struct {
	value            string
	adjacentVertices []*Vertex
}

func MakeVertex(value string) *Vertex {
	return &Vertex{value, make([]*Vertex, 0, 4)}
}

func (v *Vertex) AddVertex(friend *Vertex) {
	if v == nil || friend == nil {
		return
	}
	if slices.Contains(v.adjacentVertices, friend) {
		return
	}

	v.adjacentVertices = append(v.adjacentVertices, friend)
	friend.AddVertex(v)
}

func (v *Vertex) Search(lookUp map[string]struct{}) {

	lookUp[v.value] = struct{}{}

	fmt.Println(v.value)

	for _, friend := range v.adjacentVertices {
		if _, ok := lookUp[friend.value]; ok {
			continue
		}

		friend.Search(lookUp)
	}

}

func BFS(v *Vertex) {
	visited := map[string]struct{}{
		v.value: {},
	}

	queue := []*Vertex{v}

	for len(queue) > 0 {
		item := queue[0]
		fmt.Println(item.value)
		queue = queue[1:]

		for _, friend := range item.adjacentVertices {
			if _, ok := visited[friend.value]; !ok {
				visited[friend.value] = struct{}{}
				queue = append(queue, friend)
			}
		}

	}
}
