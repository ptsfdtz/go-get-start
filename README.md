# Go Get Start

这 11 个 Go 入门示例只使用标准库。安装 Go 1.23.2 或更高版本后，在仓库根目录运行以下命令。

```sh
go run .
go test -v ./...
go test -run '^Example_functions$' -v
```

第一条命令运行 [main.go](main.go) 的指针示例，依次打印两行 `3`。第二条命令逐个检查 [examples_test.go](examples_test.go) 中的预期输出。第三条命令只检查函数示例，把 `Example_functions` 换成对应的示例名即可单独练习其他章节。

下文摘录了示例中的关键语句。可以直接修改测试文件中对应的函数，再通过 `go test` 比较实际输出与预期输出。

## 1. 在函数中定义变量

用 `:=` 声明并初始化变量。给已有变量重新赋值时使用 `=`。

```go
a := 10
a = a + 2
fmt.Println(a) // 12
```

[运行示例 `Example_variables`](examples_test.go#L5)

## 2. 基本类型

整数有 `int` 和无符号的 `uint`，浮点数有 `float32` 和 `float64`。布尔值用 `bool`，字符串用 `string`。可用 `%T` 查看推断出的类型。

```go
ratio := 0.5
fmt.Printf("%T\n", ratio) // float64
```

[运行示例 `Example_types`](examples_test.go#L12)

## 3. 运算符

`+`、`-`、`*`、`/` 和 `%` 分别用于加、减、乘、除和取余。整数相除会舍去小数部分，要保留小数可以先转换为浮点数。

```go
a, b := 7, 2
fmt.Println(a/b, a%b)                 // 3 1
fmt.Println(float64(a) / float64(b)) // 3.5
```

`&` 和 `|` 分别计算按位与、按位或。`!` 对布尔值取反。`a++` 和 `b--` 是独立的自增、自减语句。

[运行示例 `Example_operators`](examples_test.go#L22)

## 4. 条件语句

在 `if` 中初始化的变量可用于对应的 `else` 分支。`switch` 匹配第一个满足条件的分支，默认执行完该分支就退出。

```go
if a := 10; a > 0 {
    fmt.Println(a, "is positive")
} else {
    fmt.Println(a, "is not positive")
}

n := 20
switch n {
case 10:
    fmt.Println("ten")
case 20:
    fmt.Println("twenty")
default:
    fmt.Println("other")
}
```

[运行示例 `Example_conditions`](examples_test.go#L37)

## 5. 循环语句

用 `for` 计算 1 到 5 的和。

```go
total := 0
for i := 1; i <= 5; i++ {
    total += i
}
fmt.Println(total) // 15
```

[运行示例 `Example_loops`](examples_test.go#L58)

## 6. 函数

函数可以返回多个值，也可以把另一个函数作为参数。示例里的 `swap` 交换两个数，`transformSum` 先求和，再调用传入的函数。

```go
func sum(a, b int) int {
    return a + b
}

func swap(a, b int) (int, int) {
    return b, a
}

func transformSum(a, b int, transform func(int) int) int {
    return transform(sum(a, b))
}
```

[运行示例 `Example_functions`](examples_test.go#L79)

## 7. 数组与切片

数组的长度固定。切片可以访问底层数组的一段内容，修改共享元素会影响原数组。`make([]int, 0, 3)` 创建长度为 0、容量为 3 的切片。

```go
arr := [3]int{1, 2, 3}
values := arr[:2]
values[0] = 9
fmt.Println(arr, values) // [9 2 3] [9 2]

other := make([]int, 0, 3)
other = append(other, 4, 5)
fmt.Println(len(other), cap(other), other) // 2 3 [4 5]
```

[运行示例 `Example_arrays`](examples_test.go#L91)

## 8. 键值对

读取 `map` 时可同时取得键是否存在的布尔值。这个值可以区分已有的零分记录与缺失记录。

```go
scores := map[string]int{"Alice": 0}
value, ok := scores["Alice"]
fmt.Println(value, ok) // 0 true
value, ok = scores["Bob"]
fmt.Println(value, ok) // 0 false
```

[运行示例 `Example_maps`](examples_test.go#L104)

## 9. 结构体

用 `type` 声明结构体类型，实例通过 `p.name` 和 `p.age` 访问字段。

```go
type Person struct {
    name string
    age  int
}
```

[运行示例 `Example_structs`](examples_test.go#L123)

## 10. 指针

`&p` 取得变量的地址，`*q` 读写这个地址上的值。修改 `*q` 后，读取 `p` 也得到 3。

```go
p := 1
q := &p
*q = 3
fmt.Println(*q) // 3
fmt.Println(p)  // 3
```

[运行示例 `Example_pointers`](examples_test.go#L129)

## 11. 方法

在函数名前声明接收者就可以定义方法。示例创建 `Person{name: "Alice", age: 20}`，再调用它的 `sayHello` 方法。

```go
func (p *Person) sayHello() {
    fmt.Println("Hello, my name is", p.name)
}
```

[运行示例 `Example_methods`](examples_test.go#L140)
