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
		fmt.Printf("MX lookup failed for %q: %v\n", domain, err)
		return
	}

	sort.Slice(records, func(i, j int) bool {
		return records[i].Pref < records[j].Pref
	})

	fmt.Println("\nDomain:", domain)
	fmt.Println("\nMX Records:")

	for i, record := range records {

		fmt.Printf("\n%d. Host: %s\n", i+1, record.Host)
		fmt.Printf("   Priority: %d\n", record.Pref)

		ips, err := net.LookupHost(record.Host)

		if err != nil {
			fmt.Printf("   IP lookup failed: %v\n", err)
			continue
		}

		fmt.Println("   IP Addresses:")

		for _, ip := range ips {
			fmt.Printf("    - %s\n", ip)
		}

		fmt.Println()
	}
}
