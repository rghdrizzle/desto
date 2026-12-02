package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"rghdrizzle/destoNode/transport"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/core/protocol"
	"github.com/libp2p/go-libp2p/p2p/net/gostream"
	"google.golang.org/grpc"
)

type Server struct {
	store ShardStore
	transport.UnimplementedDestoServer
	listener   net.Listener
	Host       host.Host
	PeerId     peer.ID
	grpcServer *grpc.Server
}

type ShardStore interface {
	Put(ctx context.Context, data io.Reader, size int64) (string, error)
	Get(ctx context.Context, cid string) ([]byte, error)
	Close() error
	// Pin(ctx context.Context, cid string) error
}

func NewServer() *Server {
	return &Server{store: NewBoxoStore()}
}

const destoProtocol protocol.ID = "desto/storagenode/1.0"

func (s *Server) Start(ready chan struct{}) {
	// TODO: create key which can be resused by the node even if it restarts. Currently the node creates new random keys at every start
	privKey, err := CreateOrFetchPrivKeyForLibp2p()
	if err != nil {
		fmt.Println("Error in generating key or loading key:",err)
	}
	node, err := libp2p.New(
		libp2p.Identity(privKey),
		libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/3002"),
	)
	ln, err := gostream.Listen(node, destoProtocol)
	fmt.Println("Listen addresses:", node.Addrs())
	s.Host = node
	s.PeerId = node.ID()
	fmt.Println("server node ID:", node.ID())
	//ln, err := net.Listen("tcp", ":3002")
	defer s.store.Close()
	if err != nil {
		log.Fatal(err)
	}
	s.grpcServer = grpc.NewServer()
	transport.RegisterDestoServer(s.grpcServer, s)
	fmt.Println("Registered grpc server")
	close(ready)
	if err := s.grpcServer.Serve(ln); err != nil {
		log.Fatal(err)
	}
}

func (s *Server) SendFile(context context.Context, file *transport.File) (*transport.Cid, error) {
	fmt.Println("Sending file")
	buf := new(bytes.Buffer)
	// var size int64
	// var shardInd int32
	// binary.Read(conn, binary.LittleEndian, &shardInd)
	// binary.Read(conn, binary.LittleEndian, &size) // binary.Read() reads bytes from the connection and deserializes them into a value.
	// // Both must use the same byte order (BigEndian/LittleEndian).
	reader := bytes.NewReader(file.Data)
	n, err := io.CopyN(buf, reader, file.Size)
	if err != nil {
		log.Fatal(err)
	}
	cid, err := s.store.Put(context, buf, file.Size)
	if err != nil {
		fmt.Println("Error is storing in shard store:", err)
	}
	fmt.Print(buf.Bytes())
	fmt.Println("Number of bytes:", n)
	fmt.Println("CID from IPFS:", cid)
	return &transport.Cid{Cid: cid}, nil
}

func (s *Server) RetrieveFile(context context.Context, cid *transport.Cid) (*transport.File, error) {
	fmt.Println("Fetching shard for retreival")
	data, err := s.store.Get(context, cid.Cid)
	if err != nil {
		fmt.Println("Error fetching shard from store:", err)
	}
	return &transport.File{Data: data}, nil
}

func (s *Server) readLoop(conn net.Conn) error {
	buf := new(bytes.Buffer)
	fmt.Println("Reading data")
	for {
		var size int64
		var shardInd int32
		binary.Read(conn, binary.LittleEndian, &shardInd)
		binary.Read(conn, binary.LittleEndian, &size) // binary.Read() reads bytes from the connection and deserializes them into a value.
		// Both must use the same byte order (BigEndian/LittleEndian).

		n, err := io.CopyN(buf, conn, size)
		if err != nil {
			log.Fatal(err)
		}
		cid, err := s.store.Put(context.Background(), buf, size)
		if err != nil {
			fmt.Println("Error is storing in shard store:", err)
		}
		fmt.Print(buf.Bytes())
		fmt.Println("Number of bytes:", n)
		fmt.Println("CID from IPFS:", cid)
	}

}

func (s *Server) Stop() {
	s.grpcServer.GracefulStop()
	s.Host.Close()
}

func main() {
	ready := make(chan struct{})
	server := NewServer()
	// for making sure server is ready to serve requests
	go server.Start(ready)
	<-ready // when the channel is closed we will know that it is ready
	select {}
}

func CreateOrFetchPrivKeyForLibp2p() (crypto.PrivKey, error) {
	filename := "key"
	storeDir := GetStoreDir("desto-node-keys")
	path := filepath.Join(storeDir, filename)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		// file exists
		keyBytes ,err := os.ReadFile(path)
		if err!=nil{
			return nil,err
		}
		loadedPrivKey ,err:= crypto.UnmarshalPrivateKey(keyBytes)
		if err!=nil{
			return nil,err
		}
		return loadedPrivKey,nil
	} else {
		file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
		if err != nil {
			return nil, err
		}
		defer file.Close()
		privKey, _, err := crypto.GenerateECDSAKeyPair(rand.Reader)
		if err != nil {
			fmt.Println("Error in generating key")
		}
		keyBytes, err := crypto.MarshalPrivateKey(privKey)
		if err != nil {
			return nil, err
		}
		_, err = file.Write(keyBytes)
		if err != nil {
			return nil, err
		}
		if err := file.Sync(); err != nil {
			return nil, err
		}
		return privKey,nil
	}

}
