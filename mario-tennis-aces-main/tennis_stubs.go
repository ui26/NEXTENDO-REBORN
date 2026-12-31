package main

// Mario Tennis Aces-specific protocol handling.
//
// DataStore (0x73) is not implemented by nextendo-nex; ARMS, Splatoon 2, and
// SSBU all needed a stub to get past online bring-up (SSBU soft-locks entering
// the online menu if these getters answer NotImplemented). Every call is
// logged with protocol + method so a real implementation can be written from
// the first run's log, matching arms_stubs.go's approach (this file's origin).

import (
	"fmt"
	"sync/atomic"

	nex "github.com/NextendoNetwork/nextendo-nex"
)

const protocolDataStore uint16 = 0x73
const resultDataStoreNotFound uint32 = 0x80690004

// methodDataStorePostMetaBinary: real bug found via live testing 2026-08-16 —
// this is a WRITE (upload an object's metadata, kinnay/NintendoClients'
// DataStorePreparePostParam), not a list query. Answering it with the generic
// "empty list" every other unhandled DataStore method gets left the client
// with no object id for whatever it just tried to post (tournament entry data)
// and it silently died right there — reconnect-loop with no further progress,
// no client-visible error until several retries later. Real response shape per
// kinnay: u64 data_id.
const methodDataStorePostMetaBinary uint32 = 21

// piaKeepalivePacketType is the undocumented PRUDP packet type 8 that Pia sends
// as a periodic keepalive on the secure stream. Harmless to register even if
// this title's Pia version never sends it.
const piaKeepalivePacketType uint8 = 8

// nextDataStoreID hands out fake-but-unique object ids for PostMetaBinary. Not
// persisted — good enough since nothing here actually stores/retrieves the
// posted object yet (that's the next gap once a real GetMeta/GetObjectInfos
// call is seen from a client).
var nextDataStoreID uint64

func replayHandler(proto uint16) nex.RMCHandler {
	return func(conn *nex.Connection, req *nex.RMCMessage) *nex.RMCMessage {
		s := conn.Settings

		if proto == protocolDataStore && req.Method == 8 {
			fmt.Printf("[Tennis DataStore] 0x73.8 pid=%d callID=%d -> NotFound 0x%08x\n",
				conn.PID, req.CallID, resultDataStoreNotFound)
			return nex.NewRMCError(s, proto, req.CallID, resultDataStoreNotFound)
		}

		if proto == protocolDataStore && req.Method == methodDataStorePostMetaBinary {
			id := atomic.AddUint64(&nextDataStoreID, 1) | (1 << 40) // keep clear of any real low ids
			out := nex.NewStreamOut(s)
			out.U64(id)
			fmt.Printf("[Tennis DataStore] 0x73.21 PostMetaBinary pid=%d callID=%d -> data_id=%d\n",
				conn.PID, req.CallID, id)
			return nex.NewRMCSuccess(s, proto, req.Method, req.CallID, out.Bytes())
		}

		out := nex.NewStreamOut(s)
		out.U32(0) // empty list / count = 0
		fmt.Printf("[Tennis stub] proto=%#x method=%d call=%d pid=%d -> empty list (stub)\n",
			req.Protocol, req.Method, req.CallID, conn.PID)
		return nex.NewRMCSuccess(s, proto, req.Method, req.CallID, out.Bytes())
	}
}

func setupTennisStubs(endpoint *nex.Endpoint) {
	if envOr("TENNIS_DATASTORE_STUB", "1") != "0" {
		endpoint.Register(protocolDataStore, replayHandler(protocolDataStore))
		fmt.Println("[Tennis Init] DataStore(0x73) stub registered (TENNIS_DATASTORE_STUB=0 to disable)")
	} else {
		fmt.Println("[Tennis Init] DataStore(0x73) stub DISABLED — 0x73 will answer NotImplemented")
	}

	endpoint.RegisterCustomPacketHandler(piaKeepalivePacketType, func(c *nex.Connection, p *nex.Packet) {
		if p.HasFlag(nex.FlagNeedACK) {
			c.SendAck(p)
		}
		fmt.Printf("[Tennis Type8] Pia keepalive seqID=%d pid=%d -> ACK\n", p.PacketID, c.PID)
	})
}
