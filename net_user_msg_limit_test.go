// Copyright IBM Corp. 2013, 2026
// SPDX-License-Identifier: MPL-2.0

package memberlist

import (
	"fmt"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// sizeDelegate reports the length of each user message it receives.
type sizeDelegate struct {
	MockDelegate
	sizes chan int
}

func (d *sizeDelegate) NotifyMsg(msg []byte) {
	d.sizes <- len(msg)
}

func TestSendReliable_SizeLimit(t *testing.T) {
	c1 := DefaultLANConfig()
	c1.Name = "sender"
	c1.BindAddr = "127.0.0.1"
	c1.BindPort = 0
	c1.LogOutput = io.Discard
	sender, err := Create(c1)
	require.NoError(t, err)
	t.Cleanup(func() { _ = sender.Shutdown() })

	sizes := make(chan int, 2)
	c2 := DefaultLANConfig()
	c2.Name = "receiver"
	c2.BindAddr = "127.0.0.1"
	c2.BindPort = 0
	c2.LogOutput = io.Discard
	c2.Delegate = &sizeDelegate{sizes: sizes}
	receiver, err := Create(c2)
	require.NoError(t, err)
	t.Cleanup(func() { _ = receiver.Shutdown() })

	_, err = sender.Join([]string{receiver.LocalNode().Address()})
	require.NoError(t, err)

	// A message at the limit is delivered.
	require.NoError(t, sender.SendReliable(receiver.LocalNode(), make([]byte, maxUserMsgBytes)))
	select {
	case n := <-sizes:
		require.Equal(t, maxUserMsgBytes, n)
	case <-time.After(15 * time.Second):
		t.Fatal("timed out waiting for a message at the limit")
	}

	// One byte over the limit is rejected by the sender instead of being
	// silently dropped by the receiver.
	err = sender.SendReliable(receiver.LocalNode(), make([]byte, maxUserMsgBytes+1))
	require.EqualError(t, err, fmt.Sprintf("user message length (%d) exceeds limit", maxUserMsgBytes+1))
}
