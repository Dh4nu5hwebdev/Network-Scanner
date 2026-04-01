package scanner

import (
	"network-scanner/utils"
	"sync"
)

func StartScan(host string) []string {
	var wg sync.WaitGroup
	resultsChan := make(chan string, len(utils.Ports))

	for _, port := range utils.Ports {
		wg.Add(1)
		go ScanWorker(host, port, &wg, resultsChan)
	}

	wg.Wait()
	close(resultsChan)

	var results []string
	for res := range resultsChan {
		results = append(results, res)
	}

	return results
}
