package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/libp2p/go-libp2p"
	dht "github.com/libp2p/go-libp2p-kad-dht"
	"github.com/libp2p/go-libp2p/core/peer"
	libp2pquic "github.com/libp2p/go-libp2p/p2p/transport/quic"
	"github.com/multiformats/go-multiaddr"
)

var guardianPeerIDs = []string{
	"12D3KooWM1o19bZqGj5eg4q86e1jN69xfvJXGrcpvDYxXygp2d9N",
	"12D3KooWMG5vwSeV8Hh4egN4Pv75bEeqSbBBGTHd5wfNo9TC1rfi",
	"12D3KooWNtjQMg8A1jfcuEuP8j2Wb9SpbXu5Nd277Tk2SdTd3M6g",
	"12D3KooWDhNF2df7Wr25U3Vwx3E4rEzyRYC6GF1Tf59RRtcDari6",
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	ba, _ := multiaddr.NewMultiaddr("/ip4/34.141.176.99/udp/8999/quic/p2p/12D3KooWM1o19bZqGj5eg4q86e1jN69xfvJXGrcpvDYxXygp2d9N")
	bp, _ := peer.AddrInfoFromP2pAddr(ba)
	h, err := libp2p.New(libp2p.Transport(libp2pquic.NewTransport), libp2p.ListenAddrStrings("/ip4/0.0.0.0/udp/0/quic"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer h.Close()
	fmt.Println("Local:", h.ID())
	d, _ := dht.New(ctx, h, dht.ProtocolPrefix("//wormhole/dev"), dht.Mode(dht.ModeClient))
	defer d.Close()
	fmt.Println("Connecting to guardian-0...")
	if err := h.Connect(ctx, *bp); err != nil {
		fmt.Fprintln(os.Stderr, "connect failed:", err)
		os.Exit(1)
	}
	fmt.Println("Connected!")
	time.Sleep(5 * time.Second)
	fmt.Println("\n=== Peerstore ===")
	for _, pid := range h.Network().Peers() {
		for _, a := range h.Peerstore().Addrs(pid) {
			fmt.Printf("%s %s\n", pid, a)
		}
	}
	fmt.Println("\n=== DHT FindPeer ===")
	names := []string{"g0", "g1-Bity", "g2-Alt", "g3-NTV"}
	for i, ps := range guardianPeerIDs {
		pid, _ := peer.Decode(ps)
		info, err := d.FindPeer(ctx, pid)
		if err != nil {
			fmt.Printf("%s: %v\n", names[i], err)
			for _, a := range h.Peerstore().Addrs(pid) {
				fmt.Printf("  peerstore: %s\n", a)
			}
			continue
		}
		for _, a := range info.Addrs {
			fmt.Printf("%s: %s\n", names[i], a)
		}
	}
}
