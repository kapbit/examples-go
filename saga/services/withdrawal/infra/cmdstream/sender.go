package cmdstream

import (
	"time"

	cmdstream "github.com/cmd-stream/cmd-stream-go"
	cln "github.com/cmd-stream/cmd-stream-go/client"
	dcln "github.com/cmd-stream/cmd-stream-go/delegate/cln"
	grp "github.com/cmd-stream/cmd-stream-go/group"
	sndr "github.com/cmd-stream/cmd-stream-go/sender"
	cdcjson "github.com/cmd-stream/codec-json-go"
	rcvr "github.com/kapbit/examples-go/saga/services/withdrawal/infra/cmdstream/receiver"
)

func MakeSender(addr string) (sndr.Sender[rcvr.Ledger], error) {
	codec := cdcjson.NewClientCodec[rcvr.Ledger](types())
	return cmdstream.NewSender(addr, codec,
		sndr.WithGroup(
			grp.WithClient[rcvr.Ledger](
				cln.WithKeepalive(
					dcln.WithKeepaliveTime(time.Second),
					dcln.WithKeepaliveIntvl(time.Second),
				),
			),
			grp.WithReconnect[rcvr.Ledger](),
		),
	)
}
