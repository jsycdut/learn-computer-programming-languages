package learn

import (
	"fmt"
)

// 控制逻辑是逻辑的主要表达， 循环、条件、顺序
func judge(factor int) {
	if factor <= 100 {
		fmt.Println("factor <= 100")
	} else {
		switch factor {
		case 101:
			fmt.Println("factor == 101")
		default:
			fmt.Println("factor = 101")
		}
	}
}

func loop() {
	// range遍历数组
	a := [3]int{100, 200, 300}
	for val := range a {
		fmt.Println(val)
	}
	// range遍历map
	memory := make(map[string]int)
	for key, val := range memory {
		p := fmt.Sprintf("key %s val %d", key, val)
		fmt.Println(p)
	}
	// range遍历切片
	s := make([]int, 1)
	s = append(s, 1)
	s = append(s, 2)
	for x := range s {
		fmt.Println(x)
	}
	// 简单的for循环
	for i := 1; i <= 100; i++ {
		fmt.Println(i)
	}

	idx := 0
	for idx < 100 {
		idx++
	}
}
