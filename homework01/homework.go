package homework01

import (
	"fmt"
	"slices"
)

// SingleNumber 作业1. 只出现一次的数字
// 给定一个非空整数数组，除了某个元素只出现一次以外，其余每个元素均出现两次。找出那个只出现了一次的元素。
func SingleNumber(nums []int) int {
	m := make(map[int]int)
	for i := range nums {
		_, ok := m[nums[i]]
		if ok {
			m[nums[i]]++
		} else {
			m[nums[i]] = 1
		}
	}
	fmt.Println(m)
	for k, v := range m {
		if v == 1 {
			return k
		}
	}
	return 0
}

// IsPalindrome 2. 回文数
// 判断一个整数是否是回文数
func IsPalindrome(x int) bool {
	if x < 0 || (x%10 == 0 && x != 0) {
		return false
	}
	y := 0
	for x > y {
		y = y*10 + x%10
		x /= 10
	}
	return x == y || x == y/10
}

// IsValid 3. 有效的括号
// 给定一个只包括 '(', ')', '{', '}', '[', ']' 的字符串，判断字符串是否有效
func IsValid(s string) bool {
	n := len(s)
	if n%2 == 1 {
		return false
	}
	m := map[byte]byte{
		')': '(',
		']': '[',
		'}': '{',
	}
	stack := []byte{}
	for i := 0; i < n; i++ {
		if m[s[i]] > 0 {
			if len(stack) == 0 || stack[len(stack)-1] != m[s[i]] {
				return false
			}
			stack = stack[:len(stack)-1]
		} else {
			stack = append(stack, s[i])
		}
	}
	return len(stack) == 0
}

// LongestCommonPrefix 4. 最长公共前缀
// 查找字符串数组中的最长公共前缀
func LongestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}
	s0 := strs[0]
	for j := 0; j < len(s0); j++ {
		for _, str := range strs {
			if j >= len(str) || str[j] != s0[j] {
				return s0[:j]
			}
		}
	}
	return s0
}

// PlusOne 5. 加一
// 给定一个由整数组成的非空数组所表示的非负整数，在该数的基础上加一
func PlusOne(digits []int) []int {
	for i, d := range slices.Backward(digits) {
		if d < 9 {
			digits[i]++
			return digits
		}
		digits[i] = 0
	}
	digits = append(digits, 0)
	digits[0] = 1
	return digits
}

// RemoveDuplicates 6. 删除有序数组中的重复项
// 给你一个有序数组 nums ，请你原地删除重复出现的元素，使每个元素只出现一次，返回删除后数组的新长度。
// 不要使用额外的数组空间，你必须在原地修改输入数组并在使用 O(1) 额外空间的条件下完成。
func RemoveDuplicates(nums []int) int {
	i := 1
	for j := 1; j < len(nums); j++ {
		if nums[j] != nums[j-1] {
			nums[i] = nums[j]
			i++
		}
	}
	return i
}

// Merge 7. 合并区间
// 以数组 intervals 表示若干个区间的集合，其中单个区间为 intervals[i] = [starti, endi] 。
// 请你合并所有重叠的区间，并返回一个不重叠的区间数组，该数组需恰好覆盖输入中的所有区间。
func Merge(intervals [][]int) [][]int {
	ans := [][]int{}
	mx := 0
	for _, p := range intervals {
		mx = max(mx, p[1])
	}

	diff := make([]int, mx*2+2)
	for _, p := range intervals {
		diff[p[0]*2]++
		diff[p[1]*2+1]--
	}

	sumD := 0
	start := -1
	for i, d := range diff {
		sumD += d
		if sumD > 0 {
			if start < 0 {
				start = i
			}
		} else if start >= 0 {
			ans = append(ans, []int{start / 2, i / 2})
			start = -1
		}
	}
	return ans
}

// TwoSum 8. 两数之和
// 给定一个整数数组 nums 和一个目标值 target，请你在该数组中找出和为目标值的那两个整数
func TwoSum(nums []int, target int) []int {
	m := map[int]int{}
	for i, x := range nums {
		if p, ok := m[target-x]; ok {
			return []int{i, p}
		}
		m[x] = i
	}
	return nil
}
