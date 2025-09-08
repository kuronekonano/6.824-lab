package models

import "../porcupine"
import "fmt"
import "sort"

// models 包：KV 存储模型定义，用于线性一致性验证

// KvInput KV 操作输入结构体
// 用于定义 KV 存储的操作输入参数
type KvInput struct {
	Op    uint8 // 操作类型：0 => get（获取）, 1 => put（设置）, 2 => append（追加）
	Key   string // 键
	Value string // 值（对于 get 操作可为空）
}

// KvOutput KV 操作输出结构体
// 用于定义 KV 存储的操作输出结果
type KvOutput struct {
	Value string // 操作结果值（对于 get 操作返回获取的值）
}

// KvModel KV 存储模型
// 使用 Porcupine 库定义的 KV 存储线性一致性模型
var KvModel = porcupine.Model{
	// Partition 函数：按键对操作历史进行分区
	// 每个键的操作历史独立验证，提高验证效率
	Partition: func(history []porcupine.Operation) [][]porcupine.Operation {
		m := make(map[string][]porcupine.Operation) // 按键分组的操作映射
		for _, v := range history {
			key := v.Input.(KvInput).Key // 提取操作中的键
			m[key] = append(m[key], v) // 将操作添加到对应键的分组中
		}
		keys := make([]string, 0, len(m)) // 收集所有键
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys) // 按键排序以确保确定性
		ret := make([][]porcupine.Operation, 0, len(keys)) // 创建返回的分区结果
		for _, k := range keys {
			ret = append(ret, m[k]) // 将每个键的操作分组添加到结果中
		}
		return ret // 返回按键分区的操作历史
	},
	// Init 函数：初始化状态
	// 由于已经按键分区，这里只需要初始化单个键的状态
	Init: func() interface{} {
		// 注意：我们在这里模拟单个键的值；
		// 由于已经按键分区，这样做是安全的
		return "" // 初始状态为空字符串
	},
	// Step 函数：状态转换函数
	// 定义每个操作如何改变状态以及操作是否有效
	Step: func(state, input, output interface{}) (bool, interface{}) {
		inp := input.(KvInput)   // 类型断言：转换为 KvInput
		out := output.(KvOutput) // 类型断言：转换为 KvOutput
		st := state.(string)     // 类型断言：转换为字符串状态
		
		if inp.Op == 0 {
			// get 操作：验证获取的值是否与当前状态一致
			return out.Value == st, state // 如果一致则返回 true，状态不变
		} else if inp.Op == 1 {
			// put 操作：总是有效，状态更新为新值
			return true, inp.Value // 返回 true，状态更新为输入值
		} else {
			// append 操作：总是有效，状态为当前状态追加新值
			return true, (st + inp.Value) // 返回 true，状态更新为追加后的值
		}
	},
	// DescribeOperation 函数：描述操作的可读字符串
	// 用于调试和输出操作信息
	DescribeOperation: func(input, output interface{}) string {
		inp := input.(KvInput)   // 类型断言：转换为 KvInput
		out := output.(KvOutput) // 类型断言：转换为 KvOutput
		
		switch inp.Op {
		case 0:
			// get 操作：显示键和获取的值
			return fmt.Sprintf("get('%s') -> '%s'", inp.Key, out.Value)
		case 1:
			// put 操作：显示键和设置的值
			return fmt.Sprintf("put('%s', '%s')", inp.Key, inp.Value)
		case 2:
			// append 操作：显示键和追加的值
			return fmt.Sprintf("append('%s', '%s')", inp.Key, inp.Value)
		default:
			// 无效操作：显示错误信息
			return "<invalid>"
		}
	},
}
