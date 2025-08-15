package main

 import (
"forum/internal/server"
"forum/internal/db"


 )

func main() {
	 go db.InitDB()
	 server.Server()

}
