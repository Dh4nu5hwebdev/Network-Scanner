package scanner

import (
	f "fmt"
	"net"
	"network-scanner/service"
	"sync"
	"time"
)

func ScanWorker(host string, port int, wg *sync.WaitGroup, results chan<- string) {
	defer wg.Done()
	address := f.Sprintf("%s:%d", host, port)
	f.Println("Trying:", address)
	conn, err := net.DialTimeout("tcp", address, 2*time.Second)

	if err != nil {
		return
	}
	conn.Close()

	serviceName, risk := service.DetectService(port)

	result := f.Sprintf("[OPEN] Port %d → %s → %s", port, serviceName, risk)
	results <- result
}
