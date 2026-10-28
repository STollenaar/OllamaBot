package dmlistener

import (
	"fmt"

	"github.com/disgoorg/disgo/events"
)

func Listener(dm *events.DMMessageCreate) {
	channel, _ := dm.Client().Rest.GetChannel(dm.ChannelID)
	fmt.Println(channel)
}
