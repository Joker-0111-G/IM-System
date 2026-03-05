package main

import (
	"flag"
	"fmt"
	"io"
	"net"
	"os"
)

type Client struct {
	ServerIp   string
	ServerPort int
	Name       string
	conn       net.Conn
	flag       int //当前模式
}

func NewClient(serverIp string, serverPort int) *Client {
	client := &Client{
		ServerIp:   serverIp,
		ServerPort: serverPort,
	}

	conn, err := net.Dial("tcp", fmt.Sprintf("%s:%d", serverIp, serverPort))
	if err != nil {
		fmt.Println("net.Dial err", err)
		return nil
	}
	client.conn = conn

	client.flag = 999

	return client
}

// 处理server回应 到标准输出
func (client *Client) DealResponse() {
	//一旦有client.conn 数据，直接copy到标准输出，永久监听阻断
	io.Copy(os.Stdout, client.conn)

}

func (client *Client) PublicChat() {

	var chatMsg string
	fmt.Println(">>>>>请输入聊天内容，exit 退出")
	fmt.Scanln(&chatMsg)
	for chatMsg != "exit" {
		if len(chatMsg) != 0 {
			sendMsg := chatMsg + "\n"
			_, err := client.conn.Write([]byte(sendMsg))
			if err != nil {
				fmt.Println("conn write err :", err)
				break
			}
		}

		chatMsg = ""
		fmt.Println(">>>>>请输入聊天内容，exit 退出")
		fmt.Scanln(&chatMsg)
	}

}

// 查询在线用户
func (client *Client) SelectUsers() {
	sendMsg := "who\n"
	_, err := client.conn.Write([]byte(sendMsg))
	if err != nil {
		fmt.Println("client conn err", err)
		return
	}
}

// 私聊模式
func (client *Client) PrivateChat() {
	client.SelectUsers()
	fmt.Println("请输入聊天对象用户名，exit 退出")
	var remmoteName string
	fmt.Scanln(&remmoteName)

	var chatMsg string

	for remmoteName != "exit" {
		fmt.Println(">>>>>>请输入消息内容， exit 退出")
		fmt.Scanln(&chatMsg)

		for chatMsg != "exit" {
			if len(chatMsg) != 0 {
				sendMsg := "to|" + remmoteName + "|" + chatMsg + "\n"
				_, err := client.conn.Write([]byte(sendMsg))
				if err != nil {
					fmt.Println("conn write err :", err)
					break
				}
			}

			chatMsg = ""
			fmt.Println(">>>>>请输入聊天内容，exit 退出")
			fmt.Scanln(&chatMsg)
		}

		client.SelectUsers()
		fmt.Println("请输入聊天对象用户名，exit 退出")
		fmt.Scanln(&remmoteName)
	}
}

func (client *Client) UpdataName() bool {
	fmt.Println(">>>>请输入用户名：\n")
	fmt.Scanln(&client.Name)

	sendMsg := "rename|" + client.Name + "\n"
	_, err := client.conn.Write([]byte(sendMsg))
	if err != nil {
		fmt.Println("conn.Write err: ", err)
		return false
	}
	return true
}

func (client *Client) menu() bool {
	fmt.Println("1.公聊模式")
	fmt.Println("2.私聊模式")
	fmt.Println("3.更新用户名")
	fmt.Println("0.退出")

	var flag int
	fmt.Scanln(&flag)

	if flag >= 0 && flag <= 3 {
		client.flag = flag
		return true
	} else {
		fmt.Println(">>>>>请输入合法的数字")
		return false
	}

}

func (client *Client) Run() {
	for client.flag != 0 {
		for client.menu() != true {

		}

		switch client.flag {
		case 1:
			client.PublicChat()
			break

		case 2:
			client.PrivateChat()
			break

		case 3:
			//更新用户名
			client.UpdataName()
			break

		}
	}
}

var serverIp string
var serverPort int

// ./client -ip 127.0.0.1 -port 8888
func init() {
	flag.StringVar(&serverIp, "ip", "127.0.0.1", "设置服务器IP地址（默认127.0.0.1）")
	flag.IntVar(&serverPort, "port", 8888, "设置服务器端口（默认8888）")
}

func main() {

	//命令行解析
	flag.Parse()

	client := NewClient(serverIp, serverPort)
	if client == nil {
		fmt.Println(">>>>>链接服务器失败...")
		return
	}

	//
	go client.DealResponse()

	fmt.Println("链接服务器成功")

	//启动客户端业务
	client.Run()
}
