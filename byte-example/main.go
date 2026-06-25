package main

import "fmt"

func main() {

    msg := []byte{72, 101, 108, 108, 111, 32, 79, 118, 105}

    fmt.Println("Bytes:", msg)
    fmt.Println("Text:", string(msg))
}

