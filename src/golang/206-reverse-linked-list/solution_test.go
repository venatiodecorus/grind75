package golang

import "testing"

func TestReverseList(t *testing.T) {
	tests := []struct {
		name string
		head []int
		want []int
	}{
		{
			name: "Example 1: head = [1,2,3,4,5]",
			head: []int{1, 2, 3, 4, 5},
			want: []int{5, 4, 3, 2, 1},
		},
		{
			name: "Example 2: head = [1,2]",
			head: []int{1, 2},
			want: []int{2, 1},
		},
		{
			name: "Example 3: head = []",
			head: []int{},
			want: []int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var head *ListNode
			for i := len(tt.head) - 1; i >= 0; i-- {
				head = &ListNode{Val: tt.head[i], Next: head}
			}

			got := reverseList(head)
			for i, want := range tt.want {
				if got == nil {
					t.Fatalf("reverseList(%v): list ended at index %d; want value %d", tt.head, i, want)
				}
				if got.Val != want {
					t.Errorf("reverseList(%v): value at index %d = %d; want %d", tt.head, i, got.Val, want)
				}
				got = got.Next
			}
			if got != nil {
				t.Errorf("reverseList(%v): unexpected nodes after %d values", tt.head, len(tt.want))
			}
		})
	}
}
