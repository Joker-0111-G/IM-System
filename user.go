package main

import (
	"net"
	"strings"
)

type User struct{
	Name string
	Adder string
	C chan string
	Conn net.Conn
	server *Server
}

//创建一个用户的API
func NewUser(conn net.Conn,server *Server)*User{
	userAddr:=conn.RemoteAddr().String()

	user:=&User{
		Name:userAddr,
		Adder: userAddr,
		C: make(chan string),
		Conn: conn,
		server: server,
	}

	//启动监听当前User channel  
	go user.ListenMessage()

	return user
}

//用户上线
func (this *User)online(){
	//用户上线 将用户加入到OnlineMap
	this.server.mapLock.Lock()
	this.server.OnlineMap[this.Name] = this
	this.server.mapLock.Unlock()

	//广播当前用用户上线消息
	this.server.BroadCast(this, "已上线")
}

//用户下线
func (this *User)Offline(){
	//用户下线 将用户从OnlineMap删除
	this.server.mapLock.Lock()
	delete(this.server.OnlineMap,this.Name)
	this.server.mapLock.Unlock()

	//广播当前用用户上线消息
	this.server.BroadCast(this, "已下线")
}

//给当前User对应的客户端发送消息
func (this *User)sendMsg(msg string){
	this.Conn.Write([]byte(msg))
}

//用户处理消息
func (this *User)DoMessage(msg string){
	if msg=="who"{
		//查询当前在线用户有哪些
		this.server.mapLock.Lock()
		for _,user :=range this.server.OnlineMap{
			onlinemsg:="["+user.Adder+"]"+user.Name+":"+"在线...\n"
			this.sendMsg(onlinemsg)
		}
		this.server.mapLock.Unlock()

	}else if len(msg)>7&&msg[:7]=="rename|"{
		//rename|张三
		newName :=strings.Split(msg, "|")[1]

		//判断name 是否存在
		_,ok:=this.server.OnlineMap[newName]
		if ok{
			this.sendMsg("当前用户名被使用")
		}else{
			this.server.mapLock.Lock()
			delete(this.server.OnlineMap,this.Name)
			this.server.OnlineMap[newName]=this
			this.server.mapLock.Unlock()

			this.Name=newName
			this.sendMsg("您已更新用户名："+this.Name+"\n")
		}

	}else if len(msg)>4&&msg[:3]=="to|"{
		// to|张三|消息
		remoteName:=strings.Split(msg, "|")[1]

		if remoteName==" "{
			this.sendMsg("消息格式不正确，请使用 \"to|张三|你好啊。\"格式\n")
			return
		}
		remoteUser,ok:=this.server.OnlineMap[remoteName]
		if !ok{
			this.sendMsg("该用户不存在\n")
			return
		}
		content :=strings.Split(msg,"|")[2]
		if content==" "{
			this.sendMsg("无法发送改内容\n")
			return
		}
		remoteUser.sendMsg(this.Name+"对您说"+content)
	
	}else{
		this.server.BroadCast(this,msg)
	}
	
}

//监听当前USER channel  一旦有消息，转发给相应的客户端
func (this *User)ListenMessage(){
	for{
		msg :=<-this.C

		this.Conn.Write([]byte(msg+"\n"))
	}
}