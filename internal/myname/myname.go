package myname

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func MyName() {
	fmt.Print("Digite seu nome: ")
	readName := bufio.NewReader(os.Stdin)
	nameToString, err := readName.ReadString('\n')
	if err != nil {
		fmt.Println("Erro ao ler seu nome.", err)
		return
	}

	nameToString = strings.TrimSpace(nameToString)

	fmt.Printf("Seu nome é %s.", nameToString)
}
