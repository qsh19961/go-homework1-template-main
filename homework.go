package homework1

import "fmt"
import "sort"

// 1. 只出现一次的数字
// 给定一个非空整数数组，除了某个元素只出现一次以外，其余每个元素均出现两次。找出那个只出现了一次的元素。
func SingleNumber(nums []int) int {
	m1 := make(map[int]int)
	for i := 0; i < len(nums); i++ {
		fmt.Printf("索引 %d: 值 %d\n", i, nums[i])
		m1[nums[i]]++
	}
	for k, v := range m1 {
		if v == 1 {
			return k
		}
	}
	return 0
}

// 2. 回文数
// 判断一个整数是否是回文数
func IsPalindrome(x int) bool {
	if x < 0 {
		return false
	}

	// 将各位数字存入数组
	digits := []int{}
	for x > 0 {
		digits = append(digits, x%10)
		x /= 10
	}

	// 判断数组是否是回文
	left, right := 0, len(digits)-1
	for left < right {
		if digits[left] != digits[right] {
			return false
		}
		left++
		right--
	}
	return true
}

// 3. 有效的括号
// 给定一个只包括 '(', ')', '{', '}', '[', ']' 的字符串，判断字符串是否有效
func IsValid(s string) bool {
	stack := []rune{}
	pairs := map[rune]rune{
		')': '(',
		'}': '{',
		']': '[',
	}

	for _, ch := range s {
		switch ch {
		case '(', '{', '[':
			stack = append(stack, ch)
		case ')', '}', ']':
			if len(stack) == 0 || stack[len(stack)-1] != pairs[ch] {
				return false
			}
			stack = stack[:len(stack)-1]
		}
	}

	return len(stack) == 0
}

// 4. 最长公共前缀
// 查找字符串数组中的最长公共前缀
func LongestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}

	// 以第一个字符串为基准
	for i := 0; i < len(strs[0]); i++ {
		char := strs[0][i]

		// 检查其他字符串在相同位置的字符
		for j := 1; j < len(strs); j++ {
			// 如果当前字符串长度不够，或者字符不匹配
			if i >= len(strs[j]) || strs[j][i] != char {
				return strs[0][:i]
			}
		}
	}

	return strs[0] // 第一个字符串就是最长公共前缀
}

// 5. 加一
// 给定一个由整数组成的非空数组所表示的非负整数，在该数的基础上加一
func PlusOne(digits []int) []int {
	n := len(digits)

	// 从最后一位开始加一
	for i := n - 1; i >= 0; i-- {
		if digits[i] < 9 {
			digits[i]++ // 直接加一，没有进位
			return digits
		}
		digits[i] = 0 // 当前位变为0，进位到前一位
	}

	// 如果所有位都是9，需要在最前面添加1
	return append([]int{1}, digits...)
}

// 6. 删除有序数组中的重复项
// 给你一个有序数组 nums ，请你原地删除重复出现的元素，使每个元素只出现一次，返回删除后数组的新长度。
// 不要使用额外的数组空间，你必须在原地修改输入数组并在使用 O(1) 额外空间的条件下完成。
func RemoveDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	count := 1 // 第一个元素肯定不重复

	for i := 1; i < len(nums); i++ {
		if nums[i] != nums[i-1] {
			nums[count] = nums[i]
			count++
		}
	}

	return count
}

// 7. 合并区间
// 以数组 intervals 表示若干个区间的集合，其中单个区间为 intervals[i] = [starti, endi] 。
// 请你合并所有重叠的区间，并返回一个不重叠的区间数组，该数组需恰好覆盖输入中的所有区间。
func Merge(intervals [][]int) [][]int {
	if len(intervals) == 0 {
		return intervals
	}

	// 按起始点排序
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	merged := [][]int{intervals[0]}

	for i := 1; i < len(intervals); i++ {
		last := merged[len(merged)-1]

		// 检查是否重叠
		if intervals[i][0] <= last[1] {
			// 合并区间
			if intervals[i][1] > last[1] {
				last[1] = intervals[i][1]
			}
		} else {
			// 不重叠，直接添加
			merged = append(merged, intervals[i])
		}
	}

	return merged
}

// 8. 两数之和
// 给定一个整数数组 nums 和一个目标值 target，请你在该数组中找出和为目标值的那两个整数
func TwoSum(nums []int, target int) []int {
	// 创建map存储数字到索引的映射
	numMap := make(map[int]int)

	for i, num := range nums {
		complement := target - num
		// 检查补数是否在map中
		if index, exists := numMap[complement]; exists {
			return []int{index, i}
		}
		// 将当前数字和索引存入map
		numMap[num] = i
	}

	return nil // 题目保证有解，这里返回nil安全
}
