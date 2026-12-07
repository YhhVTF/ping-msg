package schat

import (
	"fyne.io/fyne/v2/widget"

	"github.com/YhhVTF/ping-msg/chat"
	ping "github.com/YhhVTF/ping-msg/global"
	"github.com/YhhVTF/ping-msg/log"
	options "github.com/YhhVTF/ping-msg/opt"
	"github.com/YhhVTF/ping-msg/user"
)

func entryMessageOnSubmitted(g *ScreenChat, text string, c *chat.ChatCache, u *user.UserCache) {
	log.Info.Printf("Widget EntryMessage submitted (%s)\n", text)

	// If there's no text in the entry or Ping isn't connected to the server, don't continue
	if text == "" || !ping.Connected {
		return
	}

	// Send new ADD chat request net.serverSend
	g.ChatRequestAdd(text, c, u)

	// Clear the entry
	g.Widgets.EntryMessage.SetText("")
	// Reset ScreenChat.Selections.ReplyingTo
	c.ThisChat.Selections.ReplyingTo = make([]int, 0)
	g.RefreshReplyBar(c.ThisChat)
}

func createEntryMessage(g *ScreenChat, u *user.UserCache, opt *options.Options) *widget.Entry {
	// Initialize message entry
	entry := widget.NewEntry()
	entry.PlaceHolder = opt.GUIText.EntryMessage.Label
	entry.OnSubmitted = func(text string) {
		entryMessageOnSubmitted(g, text, ping.ChatCache, u)
	}
	return entry
}
