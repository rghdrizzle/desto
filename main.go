package main

import (
	"fmt"
	"log"
	"os"
	client "rghdrizzle/desto/client"

	// sn "rghdrizzle/desto/storageNode"
	// "time"
	"strconv"
	"bytes"

	//"github.com/libp2p/go-libp2p/core/host"
)

func main() {
	var serverPeerId string
	var serverHostAddr string
	fmt.Println("Enter the server peerID:")
	fmt.Scanln(&serverPeerId)
	fmt.Println("Enter the server host addrr:")
	fmt.Scanln(&serverHostAddr)
	client.ClientObj.TempPeerId = serverPeerId
	client.ClientObj.ServerHostAddr = serverHostAddr
	//fmt.Println("serve host recorded in client:", client.ClientObj.ServerHost.Addrs())
	fmt.Println("server peer id recorded in client", client.ClientObj.TempPeerId)
	image1, _ := os.ReadFile("pixil-frame-0(5).png")
	testFiles := [][]byte{
		[]byte("Testing string 1"),
		[]byte("Testing string 2"),
		image1,
	}
	fileId := []string{}
	for i := range testFiles {
		file := testFiles[i]
		fmt.Println("Testing starts: ")
		fileid, err := client.SendFile(file, ("test" + strconv.Itoa((i))))
		if err != nil {
			log.Fatal("Error sending file to the server:", err)
		}
		fileId = append(fileId, fileid)
	}

	for i := range fileId {
			file := testFiles[i]
			recievedData, err := client.ReceiveFile(fileId[i])
			if err != nil {
				log.Fatal("Error fetching file from the server:", err)
			}
			if !bytes.Equal(recievedData, file) {
				log.Fatal("File fetched is corrupted or not the same file uploaded")
			}
			log.Println("Files are intact and coherent after upload and retrieval")
		}
}
