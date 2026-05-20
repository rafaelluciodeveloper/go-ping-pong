package main

import (
	"fmt"
	"sync"
	"time"
)

func jogador(nome string, recebe <-chan struct{}, envia chan<- struct{}, rodadas int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < rodadas; i++ {
		<-recebe
		fmt.Println(nome)
		time.Sleep(500 * time.Millisecond)
		envia <- struct{}{}
	}
}

func main() {
	const rodadas = 5

	ping := make(chan struct{}, 1)
	pong := make(chan struct{}, 1)

	var wg sync.WaitGroup
	wg.Add(2)

	go jogador("ping", ping, pong, rodadas, &wg)
	go jogador("pong", pong, ping, rodadas, &wg)

	ping <- struct{}{}

	wg.Wait()

	fmt.Println("fim do jogo")
}
