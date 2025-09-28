//go:build !solution

package hogwarts

func dfs(course string, visited map[string]int, graph map[string][]string, res *[]string) bool {
	visited[course] = 1
	for _, depend := range graph[course] {
		if visited[depend] == 2 {
			continue
		}

		if visited[depend] == 1 {
			return true
		}

		if dfs(depend, visited, graph, res) {
			return true
		}
	}

	visited[course] = 2

	*res = append(*res, course)

	return false
}

func GetCourseList(prereqs map[string][]string) []string {
	res := []string{}
	graph := make(map[string][]string)
	visited := make(map[string]int)

	for k, v := range prereqs {
		visited[k] = 0
		for _, course := range v {
			graph[k] = append(graph[k], course)
			visited[course] = 0
		}
	}

	n := len(visited)

	for i := 0; i < n; i++ {
		for course, t := range visited {
			if t == 0 {
				if dfs(course, visited, graph, &res) {
					panic("CYCLE!!! CYCLE!!! HELP PLS:)")
				}
			}
		}
	}

	return res
}
