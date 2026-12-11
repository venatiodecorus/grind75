package golang

import "testing"

func TestMiddleNode(t *testing.T) {
	tests := []struct {
		name      string
		values    []int
		wantIndex int
	}{
		{
			name:      "Example 1: head = [1,2,3,4,5], output = [3,4,5]",
			values:    []int{1, 2, 3, 4, 5},
			wantIndex: 2,
		},
		{
			name:      "Example 2: head = [1,2,3,4,5,6], output = [4,5,6]",
			values:    []int{1, 2, 3, 4, 5, 6},
			wantIndex: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nodes := make([]ListNode, len(tt.values))
			for i, value := range tt.values {
				nodes[i].Val = value
				if i+1 < len(nodes) {
					nodes[i].Next = &nodes[i+1]
				}
			}

			want := &nodes[tt.wantIndex]
			got := middleNode(&nodes[0])
			if got != want {
				t.Errorf("middleNode(%v) = %v; want original node at index %d (value %d)", tt.values, got, tt.wantIndex, want.Val)
			}
		})
	}
}
