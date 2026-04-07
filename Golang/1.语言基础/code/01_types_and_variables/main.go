// Package main 演示 Go 类型系统与变量的核心概念
package main

import (
	"bytes"
	"fmt"
	"unsafe"
)

// ============================================================
// 练习1：自定义温度类型与转换
// ============================================================

// Celsius 摄氏温度类型
type Celsius float64

// Fahrenheit 华氏温度类型
type Fahrenheit float64

// Kelvin 开尔文（绝对温度）类型
type Kelvin float64

// ToFahrenheit 将摄氏度转换为华氏度
func (c Celsius) ToFahrenheit() Fahrenheit {
	return Fahrenheit(c*9/5 + 32)
}

// ToCelsius 将华氏度转换为摄氏度
func (f Fahrenheit) ToCelsius() Celsius {
	return Celsius((f - 32) * 5 / 9)
}

// ToKelvin 将摄氏度转换为开尔文
func (c Celsius) ToKelvin() Kelvin {
	return Kelvin(c + 273.15)
}

// String 实现 Stringer 接口
func (c Celsius) String() string {
	return fmt.Sprintf("%.1f°C", float64(c))
}

func (f Fahrenheit) String() string {
	return fmt.Sprintf("%.1f°F", float64(f))
}

func (k Kelvin) String() string {
	return fmt.Sprintf("%.1fK", float64(k))
}

// ============================================================
// 练习2：使用 iota 的自定义枚举类型
// ============================================================

// Weekday 星期枚举类型
type Weekday int

const (
	Sunday Weekday = iota
	Monday
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
)

// String 实现 Stringer 接口
func (d Weekday) String() string {
	names := [...]string{
		"Sunday", "Monday", "Tuesday", "Wednesday",
		"Thursday", "Friday", "Saturday",
	}
	if d < Sunday || d > Saturday {
		return fmt.Sprintf("Unknown(%d)", int(d))
	}
	return names[d]
}

// IsWeekend 判断是否为周末
func (d Weekday) IsWeekend() bool {
	return d == Sunday || d == Saturday
}

// ============================================================
// 练习3：探索零值
// ============================================================

// ZeroValueDemo 包含各种类型字段的结构体，用于观察零值
type ZeroValueDemo struct {
	BoolField    bool
	IntField     int
	Float64Field float64
	StringField  string
	SliceField   []int
	MapField     map[string]int
	PtrField     *int
	FuncField    func()
	ChanField    chan int
}

func exploreZeroValues() {
	var demo ZeroValueDemo
	fmt.Println("=== 零值探索 ===")
	fmt.Printf("bool    零值: %v\n", demo.BoolField)
	fmt.Printf("int     零值: %v\n", demo.IntField)
	fmt.Printf("float64 零值: %v\n", demo.Float64Field)
	fmt.Printf("string  零值: %q\n", demo.StringField)
	fmt.Printf("slice   零值: %v (nil: %v)\n", demo.SliceField, demo.SliceField == nil)
	fmt.Printf("map     零值: %v (nil: %v)\n", demo.MapField, demo.MapField == nil)
	fmt.Printf("ptr     零值: %v\n", demo.PtrField)
	fmt.Printf("func    零值: %v\n", demo.FuncField == nil)
	fmt.Printf("chan    零值: %v\n", demo.ChanField == nil)

	// 验证 bytes.Buffer 零值可用
	fmt.Println("\n--- bytes.Buffer 零值可用 ---")
	var buf bytes.Buffer
	buf.WriteString("Hello, ")
	buf.WriteString("World!")
	fmt.Println(buf.String()) // "Hello, World!"
}

// ============================================================
// 额外示例：类型大小与内存布局
// ============================================================

func showTypeSizes() {
	fmt.Println("\n=== 类型大小（字节） ===")
	fmt.Printf("bool:       %d\n", unsafe.Sizeof(bool(false)))
	fmt.Printf("int8:       %d\n", unsafe.Sizeof(int8(0)))
	fmt.Printf("int16:      %d\n", unsafe.Sizeof(int16(0)))
	fmt.Printf("int32:      %d\n", unsafe.Sizeof(int32(0)))
	fmt.Printf("int64:      %d\n", unsafe.Sizeof(int64(0)))
	fmt.Printf("int:        %d\n", unsafe.Sizeof(int(0)))
	fmt.Printf("float32:    %d\n", unsafe.Sizeof(float32(0)))
	fmt.Printf("float64:    %d\n", unsafe.Sizeof(float64(0)))
	fmt.Printf("string:     %d\n", unsafe.Sizeof(""))
	fmt.Printf("[]int:      %d\n", unsafe.Sizeof([]int{}))
	fmt.Printf("map:        %d\n", unsafe.Sizeof(map[string]int{}))
}

// ============================================================
// 额外示例：iota 位掩码应用
// ============================================================

type Permission uint8

const (
	Read    Permission = 1 << iota // 001 = 1
	Write                          // 010 = 2
	Execute                        // 100 = 4
)

func (p Permission) String() string {
	result := ""
	if p&Read != 0 {
		result += "r"
	} else {
		result += "-"
	}
	if p&Write != 0 {
		result += "w"
	} else {
		result += "-"
	}
	if p&Execute != 0 {
		result += "x"
	} else {
		result += "-"
	}
	return result
}

func (p Permission) Has(perm Permission) bool {
	return p&perm == perm
}

func demonstratePermissions() {
	fmt.Println("\n=== 权限位掩码 ===")
	readWrite := Read | Write
	fmt.Printf("ReadWrite: %s (%d)\n", readWrite, readWrite)
	fmt.Printf("Has Read?    %v\n", readWrite.Has(Read))
	fmt.Printf("Has Write?   %v\n", readWrite.Has(Write))
	fmt.Printf("Has Execute? %v\n", readWrite.Has(Execute))

	all := Read | Write | Execute
	fmt.Printf("All:       %s (%d)\n", all, all)
}

// ============================================================
// main 函数
// ============================================================

func main() {
	// --- 温度转换 ---
	fmt.Println("=== 温度转换 ===")
	boiling := Celsius(100)
	fmt.Printf("%s = %s = %s\n", boiling, boiling.ToFahrenheit(), boiling.ToKelvin())

	body := Fahrenheit(98.6)
	fmt.Printf("%s = %s\n", body, body.ToCelsius())

	freezing := Celsius(0)
	fmt.Printf("%s = %s = %s\n", freezing, freezing.ToFahrenheit(), freezing.ToKelvin())

	// --- 星期枚举 ---
	fmt.Println("\n=== 星期枚举 ===")
	for d := Sunday; d <= Saturday; d++ {
		weekend := ""
		if d.IsWeekend() {
			weekend = " (周末)"
		}
		fmt.Printf("%d: %s%s\n", d, d, weekend)
	}

	// --- 零值探索 ---
	exploreZeroValues()

	// --- 类型大小 ---
	showTypeSizes()

	// --- 权限位掩码 ---
	demonstratePermissions()
}
