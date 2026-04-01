package main

import (
	f "fmt"
	sc "network-scanner/scanner"
)

func main() {
	host := "scanme.nmap.org"

	f.Println("Starting scan on:", host)
	results := sc.StartScan(host)

	for _, res := range results {
		f.Println(res)
	}
	f.Println("Scan completed successfully..")
}
