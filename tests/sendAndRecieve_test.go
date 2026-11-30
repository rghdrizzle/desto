package tests

import (
	// "bytes"
	// "fmt"
	// "os"
	// "strconv"
	// "time"

	// //"os"
	// "rghdrizzle/desto/client"
	// //sn "rghdrizzle/desto/storageNode"
	// "testing"
)

// func TestSendandReceiveFile(t *testing.T) {

// 	ready := make(chan struct{})
// 	server := sn.NewServer()
// 	// for making sure server is ready to serve requests
// 	go server.Start(ready)
// 	<-ready // when the channel is closed we will know that it is ready
// 	client.ClientObj.TempPeerId = server.PeerId
// 	client.ClientObj.ServerHost= server.Host
// 	fmt.Println("serve host recorded in client:",client.ClientObj.ServerHost.Addrs())
// 	fmt.Println("server peer id recorded in client",client.ClientObj.TempPeerId.String())
// 	image1, _ := os.ReadFile("pixil-frame-0(5).png")
// 	testFiles := [][]byte{
// 		[]byte("Testing string 1"),
// 		[]byte("Testing string 2"),
// 		image1,
// 	}
// 	fileId := []string{}
// 	for i := range testFiles {
// 		file := testFiles[i]
// 		fmt.Println("Testing starts: ")
// 		fileid, err := client.SendFile(file, ("test" + strconv.Itoa((i))))
// 		if err != nil {
// 			t.Fatal("Error sending file to the server:", err)
// 		}
// 		fileId = append(fileId, fileid)
// 	}
// 	// simulating a server shutdown to make sure data is intact
// 	server.Stop()
// 	time.Sleep(2*time.Second)
// 	server = sn.NewServer()
// 	ready = make(chan struct{})
// 	go server.Start(ready)
// 	<-ready
// 	client.ClientObj.TempPeerId = server.PeerId
// 	client.ClientObj.ServerHost= server.Host
// 	fmt.Println("serve host recorded in client:",client.ClientObj.ServerHost.Addrs())
// 	fmt.Println("server peer id recorded in client",client.ClientObj.TempPeerId.String())
// 	defer server.Stop()
// 	for i := range fileId {
// 		file := testFiles[i]
// 		recievedData, err := client.ReceiveFile(fileId[i])
// 		if err != nil {
// 			t.Fatal("Error fetching file from the server:", err)
// 		}
// 		if !bytes.Equal(recievedData, file) {
// 			t.Fatal("File fetched is corrupted or not the same file uploaded")
// 		}
// 		t.Log("Files are intact and coherent after upload and retrieval")
// 	}
// }
