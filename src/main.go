package main

import (
	"bufio"
	"chat/src/db"
	"database/sql"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	_ = godotenv.Load()
	dbURL := os.Getenv("DATABASE_URL")
	var conn *sql.DB
	var err error

	for i := 0; i < 10; i++ {
		conn, err = sql.Open("postgres", dbURL)
		if err == nil {
			err = conn.Ping()
		}

		if err == nil {
			break
		}

		log.Printf("Warte auf Postgres... (Versuch %d/10)", i+1)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatal("Konnte keine Verbindung zur DB herstellen:", err)
	}
	defer conn.Close()

	if !db.CheckIfInitialized(conn) {
		log.Println("DB leer. Starte Initialisierung...")
		if err := db.InitDB(conn); err != nil {
			log.Fatal("Initialisierung fehlgeschlagen:", err)
		}
	} else {
		log.Println("✅ DB ist bereits initialisiert. Überspringe Init.")
	}

	log.Println("🚀 App ist bereit!")
	PORT := ":3434"
	l, err := net.Listen("tcp4", PORT)
	if err != nil {
		log.Fatal(err)
	}
	defer l.Close()

	for {
		c, err := l.Accept()
		if err != nil {
			fmt.Println(err)
			return
		}
		go handleConnection(c)
	}
}

func handleConnection(c net.Conn) {
	registerClient(c)
	defer c.Close()
	remoteAddr := c.RemoteAddr().String()
	fmt.Printf("User verbunden: %s\n", remoteAddr)
	reader := bufio.NewReader(c)
	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				fmt.Printf("User %s hat die Verbindung sauber getrennt (EOF).\n", remoteAddr)
			} else {
				fmt.Printf("Verbindungsfehler bei %s: %v\n", remoteAddr, err)
			}
			return
		}

		fmt.Printf("[%s]: %s", remoteAddr, message)
		c.Write([]byte("ACK: " + message))
	}

}

func authentication(c net.Conn) {

}
