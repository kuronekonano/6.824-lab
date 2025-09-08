package labrpc

// labrpc 包：基于通道的 RPC，用于 824 实验
//
// 模拟一个可能丢失请求、丢失回复、延迟消息和完全断开特定主机的网络
//
// 我们将使用原始的 labrpc.go 来测试你的代码以进行评分
// 因此，虽然你可以修改此代码来帮助你调试，但请在提交前针对原始版本进行测试
//
// 改编自 Go net/rpc/server.go
//
// 发送 labgob 编码的值以确保 RPC 不包含对程序对象的引用
//
// net := MakeNetwork() -- 保存网络、客户端、服务器
// end := net.MakeEnd(endname) -- 创建客户端端点，与一个服务器通信
// net.AddServer(servername, server) -- 将命名服务器添加到网络
// net.DeleteServer(servername) -- 删除命名服务器
// net.Connect(endname, servername) -- 将客户端连接到服务器
// net.Enable(endname, enabled) -- 启用/禁用客户端
// net.Reliable(bool) -- false 表示丢弃/延迟消息
//
// end.Call("Raft.AppendEntries", &args, &reply) -- 发送 RPC，等待回复
// "Raft" 是要调用的服务器结构体的名称
// "AppendEntries" 是要调用的方法的名称
// Call() 返回 true 表示服务器执行了请求且回复有效
// Call() 返回 false 表示网络丢失了请求或回复，或者服务器已关闭
// 可以在同一个 ClientEnd 上同时进行多个 Call() 调用
// 对 Call() 的并发调用可能会以乱序方式传递到服务器，因为网络可能会重新排序消息
// Call() 保证会返回（可能在延迟后），除非服务器端的处理函数不返回
// 服务器 RPC 处理函数必须将其 args 和 reply 参数声明为指针，
// 以便它们的类型与 Call() 的参数类型完全匹配
//
// srv := MakeServer()
// srv.AddService(svc) -- 一个服务器可以有多个服务，例如 Raft 和 k/v
//   将 srv 传递给 net.AddServer()
//
// svc := MakeService(receiverObject) -- 对象的方法将处理 RPC
//   类似于 Go 的 rpcs.Register()
//   将 svc 传递给 srv.AddService()

import "../labgob"
import "bytes"
import "reflect"
import "sync"
import "log"
import "strings"
import "math/rand"
import "time"
import "sync/atomic"

// reqMsg 请求消息结构体
type reqMsg struct {
	endname  interface{}     // 发送 ClientEnd 的名称
	svcMeth  string          // 服务和方法名，例如 "Raft.AppendEntries"
	argsType reflect.Type    // 参数类型
	args     []byte          // 编码后的参数
	replyCh  chan replyMsg   // 回复通道
}

// replyMsg 回复消息结构体
type replyMsg struct {
	ok    bool   // 操作是否成功
	reply []byte // 编码后的回复
}

// ClientEnd 客户端端点结构体
type ClientEnd struct {
	endname interface{}   // 此端点的名称
	ch      chan reqMsg   // Network.endCh 的副本
	done    chan struct{} // 当 Network 被清理时关闭
}

// Call 发送 RPC 并等待回复
// 返回值表示成功；false 表示没有从服务器收到回复
func (e *ClientEnd) Call(svcMeth string, args interface{}, reply interface{}) bool {
	req := reqMsg{}
	req.endname = e.endname
	req.svcMeth = svcMeth
	req.argsType = reflect.TypeOf(args)
	req.replyCh = make(chan replyMsg)

	qb := new(bytes.Buffer)
	qe := labgob.NewEncoder(qb)
	qe.Encode(args) // 编码参数
	req.args = qb.Bytes()

	// 发送请求
	select {
	case e.ch <- req:
		// 请求已发送
	case <-e.done:
		// 整个 Network 已被销毁
		return false
	}

	// 等待回复
	rep := <-req.replyCh
	if rep.ok {
		rb := bytes.NewBuffer(rep.reply)
		rd := labgob.NewDecoder(rb)
		if err := rd.Decode(reply); err != nil {
			log.Fatalf("ClientEnd.Call(): decode reply: %v\n", err)
		}
		return true
	} else {
		return false
	}
}

// Network 网络结构体
type Network struct {
	mu             sync.Mutex                    // 互斥锁
	reliable       bool                          // 是否可靠
	longDelays     bool                          // 在禁用的连接上发送时暂停很长时间
	longReordering bool                          // 有时延迟回复很长时间
	ends           map[interface{}]*ClientEnd    // 按名称存储的端点
	enabled        map[interface{}]bool          // 按端点名称存储的启用状态
	servers        map[interface{}]*Server       // 按名称存储的服务器
	connections    map[interface{}]interface{}   // 端点名称 -> 服务器名称
	endCh          chan reqMsg                   // 请求消息通道
	done           chan struct{}                 // 当 Network 被清理时关闭
	count          int32                         // RPC 总数，用于统计
	bytes          int64                         // 发送的总字节数，用于统计
}

// MakeNetwork 创建并返回一个新的 Network
func MakeNetwork() *Network {
	rn := &Network{}
	rn.reliable = true
	rn.ends = map[interface{}]*ClientEnd{}
	rn.enabled = map[interface{}]bool{}
	rn.servers = map[interface{}]*Server{}
	rn.connections = map[interface{}](interface{}){}
	rn.endCh = make(chan reqMsg)
	rn.done = make(chan struct{})

	// 单个 goroutine 处理所有 ClientEnd.Call() 调用
	go func() {
		for {
			select {
			case xreq := <-rn.endCh:
				atomic.AddInt32(&rn.count, 1) // 增加 RPC 计数
				atomic.AddInt64(&rn.bytes, int64(len(xreq.args))) // 增加字节计数
				go rn.processReq(xreq) // 处理请求
			case <-rn.done:
				return // Network 被清理时退出
			}
		}
	}()

	return rn
}

// Cleanup 清理 Network，关闭 done 通道
func (rn *Network) Cleanup() {
	close(rn.done) // 关闭 done 通道以停止处理 goroutine
}

// Reliable 设置网络是否可靠
func (rn *Network) Reliable(yes bool) {
	rn.mu.Lock()
	defer rn.mu.Unlock()

	rn.reliable = yes // 设置可靠性标志
}

// LongReordering 设置是否启用长重排序
func (rn *Network) LongReordering(yes bool) {
	rn.mu.Lock()
	defer rn.mu.Unlock()

	rn.longReordering = yes // 设置长重排序标志
}

// LongDelays 设置是否启用长延迟
func (rn *Network) LongDelays(yes bool) {
	rn.mu.Lock()
	defer rn.mu.Unlock()

	rn.longDelays = yes // 设置长延迟标志
}

// readEndnameInfo 读取端点名称信息
func (rn *Network) readEndnameInfo(endname interface{}) (enabled bool,
	servername interface{}, server *Server, reliable bool, longreordering bool,
) {
	rn.mu.Lock()
	defer rn.mu.Unlock()

	enabled = rn.enabled[endname] // 获取启用状态
	servername = rn.connections[endname] // 获取服务器名称
	if servername != nil {
		server = rn.servers[servername] // 获取服务器实例
	}
	reliable = rn.reliable // 获取可靠性设置
	longreordering = rn.longReordering // 获取长重排序设置
	return
}

// isServerDead 检查服务器是否已死亡
func (rn *Network) isServerDead(endname interface{}, servername interface{}, server *Server) bool {
	rn.mu.Lock()
	defer rn.mu.Unlock()

	if rn.enabled[endname] == false || rn.servers[servername] != server {
		return true // 服务器已禁用或已被替换
	}
	return false
}

// processReq 处理请求
func (rn *Network) processReq(req reqMsg) {
	enabled, servername, server, reliable, longreordering := rn.readEndnameInfo(req.endname)

	if enabled && servername != nil && server != nil {
		if reliable == false {
			// 短延迟
			ms := (rand.Int() % 27)
			time.Sleep(time.Duration(ms) * time.Millisecond)
		}

		if reliable == false && (rand.Int()%1000) < 100 {
			// 丢弃请求，模拟超时返回
			req.replyCh <- replyMsg{false, nil}
			return
		}

		// 执行请求（调用 RPC 处理程序）
		// 在单独的线程中，以便我们可以定期检查
		// 服务器是否已被杀死，RPC 是否应该得到失败回复
		ech := make(chan replyMsg)
		go func() {
			r := server.dispatch(req) // 分发请求
			ech <- r
		}()

		// 等待处理程序返回，
		// 但如果调用了 DeleteServer() 则停止等待，
		// 并返回错误
		var reply replyMsg
		replyOK := false
		serverDead := false
		for replyOK == false && serverDead == false {
			select {
			case reply = <-ech:
				replyOK = true
			case <-time.After(100 * time.Millisecond):
				serverDead = rn.isServerDead(req.endname, servername, server)
				if serverDead {
					go func() {
						<-ech // 排空通道以让之前创建的 goroutine 终止
					}()
				}
			}
		}

		// 如果调用了 DeleteServer()，即服务器已被杀死，则不回复
		// 这是为了避免客户端收到 Append 的肯定回复，但服务器将更新
		// 持久化到旧的 Persister 中的情况。config.go 会小心地在
		// 替换 Persister 之前调用 DeleteServer()
		serverDead = rn.isServerDead(req.endname, servername, server)

		if replyOK == false || serverDead == true {
			// 我们在等待时服务器被杀死；返回错误
			req.replyCh <- replyMsg{false, nil}
		} else if reliable == false && (rand.Int()%1000) < 100 {
			// 丢弃回复，模拟超时
			req.replyCh <- replyMsg{false, nil}
		} else if longreordering == true && rand.Intn(900) < 600 {
			// 延迟响应一段时间
			ms := 200 + rand.Intn(1+rand.Intn(2000))
			// Russ 指出这种计时器安排将减少 goroutine 的数量，
			// 这样竞态检测器就不太可能出现问题
			time.AfterFunc(time.Duration(ms)*time.Millisecond, func() {
				atomic.AddInt64(&rn.bytes, int64(len(reply.reply)))
				req.replyCh <- reply
			})
		} else {
			atomic.AddInt64(&rn.bytes, int64(len(reply.reply)))
			req.replyCh <- reply
		}
	} else {
		// 模拟无回复和最终超时
		ms := 0
		if rn.longDelays {
			// 让 Raft 测试检查领导者是否不同步发送 RPC
			ms = (rand.Int() % 7000)
		} else {
			// 许多 kv 测试要求客户端相当快速地尝试每个服务器
			ms = (rand.Int() % 100)
		}
		time.AfterFunc(time.Duration(ms)*time.Millisecond, func() {
			req.replyCh <- replyMsg{false, nil}
		})
	}

}

// MakeEnd 创建客户端端点
// 启动监听和传递的线程
func (rn *Network) MakeEnd(endname interface{}) *ClientEnd {
	rn.mu.Lock()
	defer rn.mu.Unlock()

	if _, ok := rn.ends[endname]; ok {
		log.Fatalf("MakeEnd: %v already exists\n", endname)
	}

	e := &ClientEnd{}
	e.endname = endname // 设置端点名称
	e.ch = rn.endCh // 设置通道
	e.done = rn.done // 设置完成通道
	rn.ends[endname] = e // 存储端点
	rn.enabled[endname] = false // 初始禁用
	rn.connections[endname] = nil // 初始无连接

	return e
}

// AddServer 添加服务器到网络
func (rn *Network) AddServer(servername interface{}, rs *Server) {
	rn.mu.Lock()
	defer rn.mu.Unlock()

	rn.servers[servername] = rs // 存储服务器
}

// DeleteServer 从网络中删除服务器
func (rn *Network) DeleteServer(servername interface{}) {
	rn.mu.Lock()
	defer rn.mu.Unlock()

	rn.servers[servername] = nil // 移除服务器
}

// Connect 将 ClientEnd 连接到服务器
// 一个 ClientEnd 在其生命周期内只能连接一次
func (rn *Network) Connect(endname interface{}, servername interface{}) {
	rn.mu.Lock()
	defer rn.mu.Unlock()

	rn.connections[endname] = servername // 建立连接
}

// Enable 启用/禁用 ClientEnd
func (rn *Network) Enable(endname interface{}, enabled bool) {
	rn.mu.Lock()
	defer rn.mu.Unlock()

	rn.enabled[endname] = enabled // 设置启用状态
}

// GetCount 获取服务器的传入 RPC 计数
func (rn *Network) GetCount(servername interface{}) int {
	rn.mu.Lock()
	defer rn.mu.Unlock()

	svr := rn.servers[servername] // 获取服务器
	return svr.GetCount() // 返回服务器计数
}

// GetTotalCount 获取总 RPC 计数
func (rn *Network) GetTotalCount() int {
	x := atomic.LoadInt32(&rn.count) // 原子加载计数
	return int(x)
}

// GetTotalBytes 获取总字节数
func (rn *Network) GetTotalBytes() int64 {
	x := atomic.LoadInt64(&rn.bytes) // 原子加载字节数
	return x
}

// Server 服务器结构体
// 服务器是服务的集合，所有服务共享同一个 RPC 分发器
// 这样例如 Raft 和 k/v 服务器都可以监听同一个 RPC 端点
type Server struct {
	mu       sync.Mutex          // 互斥锁
	services map[string]*Service // 服务映射
	count    int                 // 传入的 RPC 计数
}

// MakeServer 创建并返回一个新的 Server
func MakeServer() *Server {
	rs := &Server{}
	rs.services = map[string]*Service{} // 初始化服务映射
	return rs
}

// AddService 添加服务到服务器
func (rs *Server) AddService(svc *Service) {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	rs.services[svc.name] = svc // 存储服务
}

// dispatch 分发请求到相应的服务
func (rs *Server) dispatch(req reqMsg) replyMsg {
	rs.mu.Lock()

	rs.count += 1 // 增加 RPC 计数

	// 将 Raft.AppendEntries 拆分为服务名和方法名
	dot := strings.LastIndex(req.svcMeth, ".")
	serviceName := req.svcMeth[:dot]
	methodName := req.svcMeth[dot+1:]

	service, ok := rs.services[serviceName] // 查找服务

	rs.mu.Unlock()

	if ok {
		return service.dispatch(methodName, req) // 调用服务分发
	} else {
		choices := []string{}
		for k, _ := range rs.services {
			choices = append(choices, k) // 收集所有可用服务名
		}
		log.Fatalf("labrpc.Server.dispatch(): unknown service %v in %v.%v; expecting one of %v\n",
			serviceName, serviceName, methodName, choices)
		return replyMsg{false, nil}
	}
}

// GetCount 获取服务器的 RPC 计数
func (rs *Server) GetCount() int {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	return rs.count // 返回计数
}

// Service 服务结构体
// 包含可以通过 RPC 调用的方法的对象
// 单个服务器可以有多个 Service
type Service struct {
	name    string                   // 服务名称
	rcvr    reflect.Value            // 接收器值
	typ     reflect.Type             // 接收器类型
	methods map[string]reflect.Method // 方法映射
}

// MakeService 创建并返回一个新的 Service
func MakeService(rcvr interface{}) *Service {
	svc := &Service{}
	svc.typ = reflect.TypeOf(rcvr) // 获取类型
	svc.rcvr = reflect.ValueOf(rcvr) // 获取值
	svc.name = reflect.Indirect(svc.rcvr).Type().Name() // 获取名称
	svc.methods = map[string]reflect.Method{} // 初始化方法映射

	for m := 0; m < svc.typ.NumMethod(); m++ {
		method := svc.typ.Method(m) // 获取方法
		mtype := method.Type
		mname := method.Name

		// 检查方法是否适合作为处理程序
		if method.PkgPath != "" || // 是否大写？
			mtype.NumIn() != 3 || // 输入参数数量
			//mtype.In(1).Kind() != reflect.Ptr ||
			mtype.In(2).Kind() != reflect.Ptr || // 第二个参数是否为指针
			mtype.NumOut() != 0 { // 输出参数数量
			// 该方法不适合作为处理程序
		} else {
			// 该方法看起来像处理程序
			svc.methods[mname] = method // 存储方法
		}
	}

	return svc
}

// dispatch 分发方法调用
func (svc *Service) dispatch(methname string, req reqMsg) replyMsg {
	if method, ok := svc.methods[methname]; ok {
		// 准备读取参数的空间
		// Value 的类型将是指向 req.argsType 的指针
		args := reflect.New(req.argsType)

		// 解码参数
		ab := bytes.NewBuffer(req.args)
		ad := labgob.NewDecoder(ab)
		ad.Decode(args.Interface())

		// 为回复分配空间
		replyType := method.Type.In(2)
		replyType = replyType.Elem()
		replyv := reflect.New(replyType)

		// 调用方法
		function := method.Func
		function.Call([]reflect.Value{svc.rcvr, args.Elem(), replyv})

		// 编码回复
		rb := new(bytes.Buffer)
		re := labgob.NewEncoder(rb)
		re.EncodeValue(replyv)

		return replyMsg{true, rb.Bytes()}
	} else {
		choices := []string{}
		for k, _ := range svc.methods {
			choices = append(choices, k) // 收集所有可用方法名
		}
		log.Fatalf("labrpc.Service.dispatch(): unknown method %v in %v; expecting one of %v\n",
			methname, req.svcMeth, choices)
		return replyMsg{false, nil}
	}
}
