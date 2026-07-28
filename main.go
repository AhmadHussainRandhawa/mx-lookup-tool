package main

import (
	"fmt"
	"net"
	"os"
	"sort"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . <domain>")
		return
	}

	domain := os.Args[1]

	records, err := net.LookupMX(domain)

	if err != nil {
		panic(err)
	}

	sort.Slice(records, func(i, j int) bool {
		return records[i].Pref < records[j].Pref
	})

	for _, record := range records {

		fmt.Println("Host:", record.Host)
		fmt.Println("Priority:", record.Pref)

		ips, err := net.LookupHost(record.Host)

		if err != nil {
			fmt.Println("IP lookup failed:", err)
			continue
		}

		fmt.Println("IPs:")

		for _, ip := range ips {
			fmt.Println(" ", ip)
		}

		fmt.Println()
	}
}
