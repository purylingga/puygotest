package main

import (
	"fmt"
	"net/http"
)

// slice
var kursus = []string{
	"kursus1",
	"kursus2",
	"kursus3",
}

var title = "## Kursus bahasa pemograman ##"

func main() {

	fmt.Println(title)

	fmt.Println("---------")

	// kursus = Addkursus(kursus, "kursus4")
	// kursus = Addkursus(kursus, "kursus5")
	// kursus = Addkursus(kursus, "kursus6")

	//ListKursus(kursus)

	http.HandleFunc("/test", showKursus)
	http.ListenAndServe(":8989", nil)

}

func showKursus(writer http.ResponseWriter, request *http.Request) {

	for _, value := range kursus {

		fmt.Fprintln(writer, value)
	}

}

func ListKursus(k []string) {

	for i, value := range k {

		fmt.Println(i+1, value)

	}

}

func Addkursus(ak []string, item string) []string {

	b := append(ak, item)

	//fmt.Println(b)
	return b

}
