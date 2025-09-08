package main

//
// 一个用于 MapReduce 的词频统计应用程序 "插件"。
//
// 构建命令：go build -buildmode=plugin wc.go
//

import "../mr"
import "unicode"
import "strings"
import "strconv"

// mrapps 包：MapReduce 应用程序示例

//
// Map 函数对每个输入文件调用一次。第一个参数是输入文件名，
// 第二个参数是文件的完整内容。你应该忽略输入文件名，
// 只关注内容参数。返回值是一个键/值对切片。
//
// Map 词频统计的 Map 函数
// filename: 输入文件名（可忽略）
// contents: 文件内容
// 返回: 键值对切片，每个单词对应一个计数为 "1" 的键值对
func Map(filename string, contents string) []mr.KeyValue {
	// 检测单词分隔符的函数。
	ff := func(r rune) bool { return !unicode.IsLetter(r) } // 非字母字符作为分隔符

	// 将内容分割成单词数组。
	words := strings.FieldsFunc(contents, ff) // 使用分隔符函数分割内容

	kva := []mr.KeyValue{} // 初始化键值对切片
	for _, w := range words {
		kv := mr.KeyValue{w, "1"} // 为每个单词创建计数为 1 的键值对
		kva = append(kva, kv)    // 将键值对添加到切片中
	}
	return kva // 返回所有单词的键值对
}

//
// Reduce 函数对每个由 map 任务生成的键调用一次，
// 参数是该键对应的所有值的列表（来自任何 map 任务）。
//
// Reduce 词频统计的 Reduce 函数
// key: 单词（键）
// values: 该单词对应的所有计数值列表（都是 "1"）
// 返回: 该单词的总出现次数（字符串形式）
func Reduce(key string, values []string) string {
	// 返回该单词的出现次数。
	return strconv.Itoa(len(values)) // 将列表长度转换为字符串
}
