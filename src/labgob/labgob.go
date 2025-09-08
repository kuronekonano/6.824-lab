package labgob

// labgob 包是 Go encoding/gob 的包装器，用于检查字段名是否大写
// 尝试通过 RPC 发送非大写的字段会导致一系列不良行为，
// 包括神秘的错误计算和彻底崩溃。因此这个包装器会警告非大写的字段名

import "encoding/gob"
import "io"
import "reflect"
import "fmt"
import "sync"
import "unicode"
import "unicode/utf8"

var mu sync.Mutex // 互斥锁，用于保护共享变量
var errorCount int // 错误计数，用于 TestCapital 测试
var checked map[reflect.Type]bool // 已检查的类型映射，避免重复检查

// LabEncoder 包装了 gob.Encoder，添加了字段名检查
type LabEncoder struct {
	gob *gob.Encoder // 底层的 gob 编码器
}

// NewEncoder 创建一个新的 LabEncoder
func NewEncoder(w io.Writer) *LabEncoder {
	enc := &LabEncoder{}
	enc.gob = gob.NewEncoder(w) // 创建底层 gob 编码器
	return enc
}

// Encode 编码值，先检查字段名再调用底层编码器
func (enc *LabEncoder) Encode(e interface{}) error {
	checkValue(e) // 检查值中的字段名
	return enc.gob.Encode(e) // 调用底层 gob 编码器
}

// EncodeValue 编码反射值，先检查字段名再调用底层编码器
func (enc *LabEncoder) EncodeValue(value reflect.Value) error {
	checkValue(value.Interface()) // 检查值中的字段名
	return enc.gob.EncodeValue(value) // 调用底层 gob 编码器
}

// LabDecoder 包装了 gob.Decoder，添加了字段名检查
type LabDecoder struct {
	gob *gob.Decoder // 底层的 gob 解码器
}

// NewDecoder 创建一个新的 LabDecoder
func NewDecoder(r io.Reader) *LabDecoder {
	dec := &LabDecoder{}
	dec.gob = gob.NewDecoder(r) // 创建底层 gob 解码器
	return dec
}

// Decode 解码值，先检查字段名和默认值再调用底层解码器
func (dec *LabDecoder) Decode(e interface{}) error {
	checkValue(e) // 检查值中的字段名
	checkDefault(e) // 检查默认值
	return dec.gob.Decode(e) // 调用底层 gob 解码器
}

// Register 注册一个值类型，用于 gob 编组/解组
func Register(value interface{}) {
	checkValue(value) // 检查值中的字段名
	gob.Register(value) // 注册到底层 gob
}

// RegisterName 使用指定名称注册一个值类型
func RegisterName(name string, value interface{}) {
	checkValue(value) // 检查值中的字段名
	gob.RegisterName(name, value) // 使用名称注册到底层 gob
}

// checkValue 检查值中的字段名是否大写
func checkValue(value interface{}) {
	checkType(reflect.TypeOf(value)) // 检查类型
}

// checkType 递归检查类型中的字段名是否大写
func checkType(t reflect.Type) {
	k := t.Kind() // 获取类型种类

	mu.Lock() // 加锁保护共享变量
	// 只警告一次，并避免递归检查
	if checked == nil {
		checked = map[reflect.Type]bool{} // 初始化已检查映射
	}
	if checked[t] {
		mu.Unlock() // 如果已检查过，直接返回
		return
	}
	checked[t] = true // 标记为已检查
	mu.Unlock()

	switch k {
	case reflect.Struct: // 结构体类型
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i) // 获取字段
			rune, _ := utf8.DecodeRuneInString(f.Name) // 获取字段名的第一个字符
			if unicode.IsUpper(rune) == false { // 检查是否大写
				// 发现小写字段名
				fmt.Printf("labgob error: lower-case field %v of %v in RPC or persist/snapshot will break your Raft\n",
					f.Name, t.Name())
				mu.Lock()
				errorCount += 1 // 增加错误计数
				mu.Unlock()
			}
			checkType(f.Type) // 递归检查字段类型
		}
		return
	case reflect.Slice, reflect.Array, reflect.Ptr: // 切片、数组、指针类型
		checkType(t.Elem()) // 检查元素类型
		return
	case reflect.Map: // 映射类型
		checkType(t.Elem()) // 检查值类型
		checkType(t.Key())  // 检查键类型
		return
	default: // 其他基本类型
		return
	}
}

// checkDefault 检查值是否包含非默认值
// 如果发送 RPC 但回复结构体已被修改，就会出现这种情况
// 如果 RPC 回复包含默认值，GOB 不会覆盖非默认值
func checkDefault(value interface{}) {
	if value == nil {
		return // 空值直接返回
	}
	checkDefault1(reflect.ValueOf(value), 1, "") // 递归检查默认值
}

// checkDefault1 递归检查默认值的辅助函数
func checkDefault1(value reflect.Value, depth int, name string) {
	if depth > 3 {
		return // 限制递归深度
	}

	t := value.Type()
	k := t.Kind() // 获取类型种类

	switch k {
	case reflect.Struct: // 结构体类型
		for i := 0; i < t.NumField(); i++ {
			vv := value.Field(i) // 获取字段值
			name1 := t.Field(i).Name // 获取字段名
			if name != "" {
				name1 = name + "." + name1 // 构建完整字段路径
			}
			checkDefault1(vv, depth+1, name1) // 递归检查字段
		}
		return
	case reflect.Ptr: // 指针类型
		if value.IsNil() {
			return // 空指针直接返回
		}
		checkDefault1(value.Elem(), depth+1, name) // 检查指针指向的值
		return
	case reflect.Bool, // 布尔类型
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, // 整数类型
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, // 无符号整数类型
		reflect.Uintptr, reflect.Float32, reflect.Float64, // 指针和浮点类型
		reflect.String: // 字符串类型
		if reflect.DeepEqual(reflect.Zero(t).Interface(), value.Interface()) == false {
			mu.Lock()
			if errorCount < 1 { // 只显示一次警告
				what := name
				if what == "" {
					what = t.Name() // 使用类型名如果字段名为空
				}
				// 这个警告通常出现在代码重用相同的 RPC 回复变量进行多次 RPC 调用时，
				// 或者代码将持久化状态恢复到已有非默认值的变量中时
				fmt.Printf("labgob warning: Decoding into a non-default variable/field %v may not work\n",
					what)
			}
			errorCount += 1 // 增加错误计数
			mu.Unlock()
		}
		return
	}
}
