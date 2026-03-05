package main

import (
	"fmt"
	"io"
	"net"
	"sync"
	"time"
)

type Server struct {
	Ip   string
	Port int

	//在线用户列表
	OnlineMap map[string]*User
	mapLock   sync.RWMutex

	//消息广播的channel
	Message chan string
}

// 创建一个server 接口
func NewServer(ip string, port int) *Server {
	server := &Server{
		Ip:        ip,
		Port:      port,
		OnlineMap: make(map[string]*User),
		Message:   make(chan string),
	}

	return server
}

// 监听Message广播消息channel的goroutinue 一旦有消息发送给全部在线的user
func (this *Server) ListenMessage() {
	for {
		msg := <-this.Message
		//将msg发送给全部在线的User
		this.mapLock.Lock()
		for _, cli := range this.OnlineMap {
			cli.C <- msg
		}
		this.mapLock.Unlock()
	}
}

// 广播消息方法
func (this *Server) BroadCast(user *User, msg string) {
	sendMsg := "[" + user.Adder + "]" + user.Name + ":" + msg
	this.Message <- sendMsg
}

func (this *Server) Handler(conn net.Conn) {
	//当前连接业务
	//fmt.Println("链接建立成功")
	user := NewUser(conn, this)

	user.online()

	//监听是否活跃的channel
	islive:=make(chan bool)

	//接收客户端发送的消息
	go func() {
		buf := make([]byte, 4096)

		for {
			n, err := conn.Read(buf)
			if n == 0 {
				user.Offline()
				return
			}
			if err != nil && err != io.EOF {
				fmt.Println("Conn Read err: ", err)
				return
			}

			//提取用户消息（去除 "\n" ）
			msg := string(buf[:n-1])

			//得到的消息广播
			user.DoMessage(msg)
			
			//用户发送任意消息，戴白当前用户是活跃的
			islive <-true
		}
	}()

	//当前Handler阻塞
	for {
		select {
		case <-islive:
			//当前用户活跃的，应重置定时器
			//不用做处理，目前低的激活select，重置下面定时器
		case <-time.After(time.Second * 10):
			//已经超市
			//强制关闭当前客户端
			user.sendMsg("你被踢了！！！")

			close(user.C)

			conn.Close()
			return
		}
	}

}

// 启动服务器接口
func (this *Server) Start() {
	///Socket listen
	listener, err := net.Listen("tcp", fmt.Sprintf("%s:%d", this.Ip, this.Port))
	if err != nil {
		fmt.Println("net.listen err", err)
		return
	}
	defer listener.Close()

	//启动监听message的go程
	go this.ListenMessage()

	//accept
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("listener.Accept err", err)
			continue
		}

		//go handler
		go this.Handler(conn)
	}

	//do handler

	//close listen socket
}
