package main

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/dsx137/e2ee_demo/internal/common"
	"github.com/dsx137/e2ee_demo/internal/logging"
	"github.com/dsx137/e2ee_demo/internal/util"
	"github.com/dsx137/e2ee_demo/pkg/client"
	"github.com/dsx137/e2ee_demo/pkg/server"
)

var alice = common.User{
	UserId: common.UserId{
		Id:       "alice",
		DeviceId: "alice_device_1",
	},
	Username: "alice",
}

var bob = common.User{
	UserId: common.UserId{
		Id:       "bob",
		DeviceId: "bob_device_1",
	},
	Username: "bob",
}

func main() {
	logging.Init()
	s, err := server.New(server.NewImpl(), server.WithLogging)
	must(err)

	aliceClient, err := client.New(client.NewImpl(s, alice), client.WithSubscriber, client.WithLogging)
	must(err)

	bobClient, err := client.New(client.NewImpl(s, bob), client.WithSubscriber, client.WithLogging)
	must(err)

	defer aliceClient.Close()
	defer bobClient.Close()

	convId := util.GenerateID()
	must(aliceClient.CreateConversation(convId))
	must(aliceClient.JoinConversation(convId))
	must(bobClient.JoinConversation(convId))
	must(aliceClient.SendTextMessage(convId, "hello bob"))
	time.Sleep(100 * time.Millisecond)

	messages, err := bobClient.GetMessages(convId, 0)
	must(err)

	fmt.Printf("messages: count=%d\n", len(messages))
	for _, message := range messages {
		fmt.Printf("message: seq=%d from=%s/%s type=%s payload=%s\n", message.Sequence, message.UserId.Id, message.UserId.DeviceId, message.Type, message.Payload)
	}
}

func must(err error) {
	if err != nil {
		slog.Error("plain test failed", "error", err)
		panic(err)
	}
}
