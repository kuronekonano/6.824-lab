package kvraft

import "../labrpc"
import "crypto/rand"
import "math/big"


// Clerk 客户端结构体，用于与 KV 服务器交互
type Clerk struct {
	servers []*labrpc.ClientEnd // 服务器端点列表
	// You will have to modify this struct.
}

// nrand 生成一个随机 int64 数字
func nrand() int64 {
	max := big.NewInt(int64(1) << 62) // 2^62
	bigx, _ := rand.Int(rand.Reader, max) // 生成随机大整数
	x := bigx.Int64() // 转换为 int64
	return x
}

// MakeClerk 创建并返回一个新的 Clerk 客户端
func MakeClerk(servers []*labrpc.ClientEnd) *Clerk {
	ck := new(Clerk)
	ck.servers = servers // 设置服务器端点列表
	// You'll have to add code here.
	return ck
}

// Get 获取指定键的当前值
// 如果键不存在则返回空字符串
// 面对其他错误时会一直重试
//
// 发送 RPC 的示例代码：
// ok := ck.servers[i].Call("KVServer.Get", &args, &reply)
//
// args 和 reply 的类型（包括是否为指针）必须与 RPC 处理函数的
// 参数声明类型匹配，并且 reply 必须作为指针传递
func (ck *Clerk) Get(key string) string {

	// You will have to modify this function.
	return ""
}

// PutAppend Put 和 Append 操作共享的方法
//
// 发送 RPC 的示例代码：
// ok := ck.servers[i].Call("KVServer.PutAppend", &args, &reply)
//
// args 和 reply 的类型（包括是否为指针）必须与 RPC 处理函数的
// 参数声明类型匹配，并且 reply 必须作为指针传递
func (ck *Clerk) PutAppend(key string, value string, op string) {
	// You will have to modify this function.
}

// Put 执行 Put 操作（设置键值）
func (ck *Clerk) Put(key string, value string) {
	ck.PutAppend(key, value, "Put")
}

// Append 执行 Append 操作（追加值到现有键）
func (ck *Clerk) Append(key string, value string) {
	ck.PutAppend(key, value, "Append")
}
