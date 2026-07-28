package main

import (
	"fmt"
	"net"
)

func main() {

	records, err := net.LookupMX("gmail.com")
	if err != nil {
		panic(err)
	}

	for _, record := range records {
		fmt.Println(record.Host, record.Pref)
	}

}
