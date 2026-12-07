package schat

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/YhhVTF/ping-msg/chat"
	"github.com/YhhVTF/ping-msg/gui/screen"
	"github.com/YhhVTF/ping-msg/log"
	options "github.com/YhhVTF/ping-msg/opt"
	prot "github.com/YhhVTF/ping-msg/protocol"
	"github.com/YhhVTF/ping-msg/user"
)

// All containers to be used by chat screen
type ContainerTableChat struct {
	// Highest level container that contains all other objects in the window
	Base *fyne.Container
	// Container for objects at the bottom of the screen (like the message entry, send button, etc.)
	BottomBar *fyne.Container
	// Container for buttons at the bottom of the screen to the left of the message entry
	BottomLeftCluster *fyne.Container
	ReplyBar          *fyne.Container
	// Containers containing the messages in the chat
	Chat Chat
}

// A collection of all GUI elements to be used chat screen
type ScreenChat struct {
	ChatID int
	// All containers
	Containers ContainerTableChat
	// All widgets
	Widgets WidgetTableChat
	// The main window
	Window          fyne.Window
	OutgoingReqChat chan prot.ChatRequest // Connects to net.go
	opt             *options.Options
}

// All widgets to be used by the chat screen
type WidgetTableChat struct {
	// Button in the bottom left for attaching files to messages
	ButtonAttach *widget.Button
	// Button in the bottom bar that sends the contents of EntryMessage when pressed
	ButtonSend *widget.Button
	// Entry in the bottom bar used to type and send messages
	EntryMessage *widget.Entry
	// Cached list of message cards in the chat
	MessagesList *widget.List
}

func InitScreenChat(
	s *screen.ScreenManager, w fyne.Window,
	c *chat.ChatCache, u *user.UserCache, opt *options.Options,
	outgoingRequests chan prot.ChatRequest,
) *ScreenChat {
	log.Info.Printf("Initializing chat screen\n")

	g := &ScreenChat{}
	g.Window = w
	g.OutgoingReqChat = outgoingRequests
	g.opt = opt

	g.Widgets.ButtonAttach = createButtonAttach(g, opt)

	g.Widgets.ButtonSend = createButtonSend(g, u, opt)

	g.Containers.BottomLeftCluster =
		container.NewHBox(g.Widgets.ButtonAttach, g.Widgets.ButtonSend)

	g.Widgets.EntryMessage = createEntryMessage(g, u, opt)

	g.Widgets.MessagesList = createListMessages(g, c.ThisChat, c, u, opt)

	// Initialize chat containers
	g.Containers.Chat = NewChat()

	// Initialize bottom bar container and add the message entry and send button
	g.Containers.BottomBar = container.NewBorder(
		// top, bottom, left, right, center
		nil, nil, g.Containers.BottomLeftCluster, nil, g.Widgets.EntryMessage,
	)

	g.Containers.ReplyBar = container.NewVBox()
	bottom := container.NewVBox(g.Containers.ReplyBar, g.Containers.BottomBar)

	// Initialize the base container and add the chat scroll container and bottom bar
	g.Containers.Base = container.NewBorder(
		// top, bottom, left, right, center
		nil, bottom, nil, nil, g.Widgets.MessagesList,
	)

	g.RefreshReplyBar(c.ThisChat)
	return g
}
