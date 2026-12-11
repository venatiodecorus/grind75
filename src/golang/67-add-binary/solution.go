/*
67. Add Binary
Difficulty: Easy
https://leetcode.com/problems/add-binary/

Given two binary strings a and b, return their sum as a binary string.
*/
package golang

// import (
// 	"math/bits"
// 	"strconv"
// )

func addBinary(a string, b string) string {
	// 	n1, _ := strconv.ParseUint(a, 2, 64)
	// 	n2, _ := strconv.ParseUint(b, 2, 64)
	//
	// 	ret, _ := bits.Add64(n1, n2, 0)
	//
	// 	return strconv.FormatUint(ret, 2)

	l1 := len(a) - 1
	l2 := len(b) - 1
	var carry byte = 0
	result := []byte{}

	for ; l1 >= 0 || l2 >= 0 || carry > 0; l1, l2 = l1-1, l2-1 {
		total := carry
		if l1 >= 0 {
			total += a[l1] - '0'
		}
		if l2 >= 0 {
			total += b[l2] - '0'
		}
		result = append(result, byte(total%2)+'0')
		carry = total / 2
	}

	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}

	return string(result)

	// 	ra := slices.Reverse(a)
	// 	rb := slices.Reverse(b)
	// 	result := []byte{}
	// 	carry := 0
	// 	i := 0
	//
	// 	for ; i < len(ra) && i < len(rb); i = i + 1 {
	// 		if ra == "0" && rb == "0" {
	// 			result = append(result, 0)
	// 		} else if ra == "1" && rb == "1" {
	// 			result = append(result, 1)
	// 			carry = 1
	// 		}
	// 	}

}
