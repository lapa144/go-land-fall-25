//go:build !solution

package treeiter

type Node[N any] interface {
	comparable
	Left() N
	Right() N
}

func DoInOrder[N Node[N]](root N, f func(N)) {
	var zero N

	stack := make([]N, 0)
	cur := root

	for cur != zero || len(stack) > 0 {
		for cur != zero {
			stack = append(stack, cur)
			cur = cur.Left()
		}

		cur = stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		f(cur)
		cur = cur.Right()
	}
}
