// A simple multiplayer TCP quiz game server
package main

import (
	"fmt"
	"net"
	"sync"
)

func main() {
	Server()
}

type Score struct {
	Point int
	Conn  net.Conn
}

var (
	wg                sync.WaitGroup
	match_start       bool
	no_of_connections int
	All_scores        []Score
)
var all_conn = make(map[int]net.Conn)
var questions = map[string]string{
	`why is go faster ?
	a,dynamically typed
	b,statically typed 
	`: "b",
	`the term we say instead of thread in go
	a,os thread
	b,goroutines
	`: "b",
	`which is reliable protocal
	a,udp
	b,tcp
	`: "b",
}

func Server() {

	listener, err := net.Listen("tcp", ":1450") // open the tcp socket and binds
	if err != nil {
		fmt.Println("error in the listener - ", err)
	}
	fmt.Println("the server is running...")
	for {
		conn, err := listener.Accept() // waiting for the conncetions to accept
		if err != nil {
			fmt.Println("error in the accept - ", err)
		}
		no_of_connections += 1 //count increase when new one connects
		if no_of_connections < 4 {

			all_conn[no_of_connections] = conn //add to the all_connections
		} else {
			//to maintin the limit of more than 3 connections
			fmt.Println("the connection is full ")
			_, err := conn.Write([]byte("the connection is full "))
			if err != nil {
				fmt.Println("error while sending full - ", err)
			}
			conn.Close()
		}

		if no_of_connections == 3 {
			match_start = true

		}
		if match_start {
			for i := 1; i < 3+1; i++ {
				fmt.Println("all_conn[i] - ", all_conn[i])
				go startMatch(all_conn[i], &wg)
				wg.Add(1) //increase the count in waitgroup
			}
			break
		}
	}
	wg.Wait() //wait until all go routines completes that's task
	anounceWinner()
}

func startMatch(conn net.Conn, wg *sync.WaitGroup) {
	defer wg.Done() //to decrease the count in waitgroup -> tell that i finish my task
	var (
		no_ans_crt int
		score      Score
	)
	for question, answer := range questions {
		_, err := conn.Write([]byte(question))
		if err != nil {
			fmt.Println("err while writing - ", err)
		}

		var response = make([]byte, 1024)
		_, err = conn.Read(response)
		if err != nil {
			fmt.Println("err while reading - ", err)
		}

		if string(response[0]) == answer {
			no_ans_crt += 1 //add 1 point if the answer is correct
			conn.Write([]byte("correct answer !!"))
		} else {
			conn.Write([]byte("wrong answer !!"))
		}
	}
	score.Point = no_ans_crt
	score.Conn = conn
	All_scores = append(All_scores, score) // add the participants score to all_scores

}

func findWinner() map[net.Conn]bool {
	var winnerslist = make(map[net.Conn]bool)
	var (
		max int
	)
	//logic i used here 'To find the winners in this Quiz '

	// step1 : find max point among all_scores
	for _, each_score := range All_scores {
		if each_score.Point > max {
			max = each_score.Point
		}
	}

	//step2 : if max is 0 , then all participants fails
	if max != 0 {
		// step3 : find how many participants has same points
		for _, each_score := range All_scores {
			if each_score.Point == max {
				winnerslist[each_score.Conn] = true
			}
		}
		return winnerslist //list of winners
	} else {
		return nil //no winners
	}
}

func anounceWinner() {
	final_winner := findWinner()
	//if final_winner is nil , then no one won the match
	if final_winner == nil {
		for _, conn := range all_conn {
			conn.Write([]byte("You lost the match !! "))
		}
	} else {
		//sends winners and losers status
		for _, conn := range all_conn {
			if _, ok := final_winner[conn]; ok {
				conn.Write([]byte("Hurreh, You are the Winner !! "))
			} else {
				conn.Write([]byte("You lost the match !! "))
			}
		}
	}

}
