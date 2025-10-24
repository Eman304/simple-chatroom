package main

import (
	"fmt"
	"net"
	"net/rpc"
)

// هيكل (Struct) يمثل السيرفر
type ChatServer struct {
	messages []string // لتخزين كل الرسائل
}

// الدالة البعيدة اللي بيستدعيها العميل
func (c *ChatServer) SendMessage(msg string, reply *[]string) error {
	c.messages = append(c.messages, msg) // أضف الرسالة الجديدة
	*reply = c.messages                  // رجّع سجل الرسائل كامل
	return nil
}

func main() {
	// إنشاء نسخة من السيرفر
	chatServer := new(ChatServer)

	// تسجيل السيرفر كخدمة RPC
	rpc.Register(chatServer)

	// بدء الاستماع على المنفذ 1234
	listener, err := net.Listen("tcp", ":1234")
	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}
	defer listener.Close()

	fmt.Println("🚀 Chat Server is running on port 1234...")

	// استقبال العملاء باستمرار
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Connection error:", err)
			continue
		}
		go rpc.ServeConn(conn) // كل عميل يُخدم في Go routine
	}
}
