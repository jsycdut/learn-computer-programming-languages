package learn

import "fmt"

// 不论是动态语言还是静态语言，语言中的数据都是有类型的，毕竟一个数字和一个字符串是有本质区别的
// go语言中的数据类型，可以分为数值、布尔、字符串

// 最简单的布尔，bool，只有false和true两个值

// 数值类型分整数和浮点数，按照有无符号和可表达数值范围可以分为
// [u]int[8/16/32/64]，u代表无符号，8/16/32/64代表数据由多少个二进制位表示，越长范围越大，至于一个单纯的uint或者int，就是你的cpu支持的最大位数
// float[32/64]，浮点数
// byte是uint[8]的小名，rune是int32的小名

// string是字符串
// go使用var表达一个可变量，const表达一个不可变量，两者都是先声明，后使用，不能凭空冒出来
// 你可以在变量之后说明你的类型
var date1 int32 = 20260520

// 你要是不说，go会给你推断你的类型
var date2 = 20260520

func f0() {
	// 这是变量的自动推断的偷懒写法，但是这个写法只能被放在func里面
	date3 := 20260520
	fmt.Print(date3)
}

// ok 接下来让我们写一下使用各种数据类型来写一段宠物自我介绍，然后将它打印出来
func SelfIntroduce() {
	name := "瓜瓜"
	age := 6
	from := "四川省成都市"
	species := "猫"
	self_introduce := fmt.Sprintf("你好，我的名字是%s，来自%s，今年%d岁了，我的生物学属性是%s", name, from, age, species)
	fmt.Println(self_introduce)
}

// 一个特殊的，就是指针，它指向你的变量或者常量在内存中的地址
// *T声明一个指向T类型的指针，&variable取变量的地址，这个地址可以赋给指针
func _() {
	// 变量100
	var n = 100
	// 指针p，指向int
	var p *int = &n
	// 取p地址指针的值
	fmt.Println(*p)
	// 将p地址存的值改为33
	*p = 33
}

// 另外一个特殊的，就是可以给类型取别名，偷懒，少打几个字
type M = int8

// 类型直接是可以转换的，但是，需要你显式的说明，type(要转换的数据)
var b int8 = int8(32)
var c string = string('a')
