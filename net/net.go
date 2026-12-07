package net

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"

	"github.com/coder/websocket"

	"github.com/YhhVTF/ping-msg/chat"
	ping "github.com/YhhVTF/ping-msg/global"
	"github.com/YhhVTF/ping-msg/gui"
	"github.com/YhhVTF/ping-msg/gui/dialogs"
	"github.com/YhhVTF/ping-msg/log"
	options "github.com/YhhVTF/ping-msg/opt"
	prot "github.com/YhhVTF/ping-msg/protocol"
	"github.com/YhhVTF/ping-msg/user"
)

type authenticationError struct {
	message string
}

func (e *authenticationError) Error() string {
	return e.message
}

// StartNet connects to the server, registers the selected username, and then
// starts the chat request/response loops.
func StartNet(
	gui *gui.GUI, u *user.UserCache, c *chat.ChatCache, opt *options.Options,
) {
	showLogin := func(loginError string) {
		fyne.DoAndWait(func() {
			gui.Dialogs.Login = dialogs.InitDialogLogin(gui.Window, u, opt, loginError)
		})

		for gui.Dialogs.Login.Dialog != nil {
			time.Sleep(10 * time.Millisecond)
		}

		gui.Dialogs.Login = nil
	}

	showLogin("")

	endpoint := "wss://ping.da5h1n.uk/ws"
	if len(os.Args) > 1 {
		endpoint = websocketEndpoint(os.Args[1])
	}

	for !ping.Quit {
		log.Info.Printf("Connecting to server\n")
		wsConn, _, err := websocket.Dial(context.Background(), endpoint, nil)
		if err == nil {
			wsConn.SetReadLimit(8 << 20)
			conn := websocket.NetConn(context.Background(), wsConn, websocket.MessageText)
			decoder, registerErr := authenticateUser(conn, u)
			if registerErr == nil {
				ping.Connected = true
				log.Info.Printf("Successfully connected as user %s\n", u.ThisUser.Username)

				// Get metadata for chats this user has joined from the server and initialized sidebar chats list
				getJoinedChatsErr := getJoinedChats(conn, c, u)
				if getJoinedChatsErr != nil {
					log.Error.Printf("Failed to get joined chats: %s\n", getJoinedChatsErr)
				} else {
					fyne.DoAndWait(func() { gui.Sidebar.InitChatsList(c, u) })
				}

				if gui.Dialogs.ConnectionIssues != nil {
					fyne.DoAndWait(func() {
						gui.Dialogs.ConnectionIssues.Dialog.Dismiss()
					})
					gui.Dialogs.ConnectionIssues = nil
				}

				u.ForgetPfpRequests()
				requestPfps(gui, u, []string{u.ThisUser.Username})

				connDone := make(chan bool)
				go HandleServerCommunication(conn, decoder, gui, c, u, opt, connDone)
				<-connDone
				ping.Connected = false
				log.Error.Printf("Connection lost. Reconnecting in 5 seconds...\n")
				time.Sleep(5 * time.Second)
				continue
			}

			conn.Close()

			var authErr *authenticationError
			if errors.As(registerErr, &authErr) {
				showLogin(authErr.Error())
				continue
			}

			err = registerErr
			
		}
		log.Error.Printf("Failed to connect or register with server: %s\n", err)
		if gui.Dialogs.ConnectionIssues == nil {
			fyne.DoAndWait(func() {
				gui.Dialogs.ConnectionIssues =
					dialogs.InitDialogConnIssues(gui.Window, err, opt)
			})
		}
		time.Sleep(5 * time.Second)
	}
}

func websocketEndpoint(value string) string {
	if !strings.HasPrefix(value, "ws://") && !strings.HasPrefix(value, "wss://") {
		value = "ws://" + value
	}
	addressAndPath := strings.TrimPrefix(strings.TrimPrefix(value, "wss://"), "ws://")
	if !strings.Contains(addressAndPath, "/") {
		value += "/ws"
	}
	return value
}

func getJoinedChats(conn net.Conn, c *chat.ChatCache, u *user.UserCache) error {
	// -- Get metadata for all chats the user has joined -- //
	request := prot.ChatMetadataRequest{
		ChatID:   u.ThisUser.MemberOf,
		Type:     prot.ChatMetadataRequestGet,
		Username: u.ThisUser.Username,
	}

	if err := json.NewEncoder(conn).Encode(request); err != nil {
		return err
	}

	var response prot.ChatMetadataResponse
	if err := json.NewDecoder(conn).Decode(&response); err != nil {
		return err
	}

	// Cache metadata for these chats
	for _, chatMD := range response.Metadata {
		c.Chats[chatMD.ID] = chat.NewChat(&chatMD)
	}

	if len(response.Metadata) != len(u.ThisUser.MemberOf) {
		log.Error.Printf(
			"Server sent metadata for %d of the %d chats %s has joined\n",
			len(response.Metadata), len(u.ThisUser.MemberOf), u.ThisUser.Username,
		)
	}
	return nil
}

func authenticateUser(conn net.Conn, u *user.UserCache) (*json.Decoder, error) {
	if u.PendingUsername == "" || u.PendingPassword == "" {
		return nil, fmt.Errorf("no account credentials were added")
	}

	request := prot.UserRequest{
		Type:     u.PendingAuthType,
		Username: u.PendingUsername,
		Password: u.PendingPassword,
	}
	if err := json.NewEncoder(conn).Encode(request); err != nil {
		return nil, err
	}

	decoder := json.NewDecoder(conn)

	var response prot.UserResponse
	if err := decoder.Decode(&response); err != nil {
		return nil, err
	}
	if response.Error != prot.NO_ERR {
		return nil, &authenticationError{
			message: response.Error,
		}
	}
	if response.User.Username == prot.SERVER_USERNAME ||
		response.User.Username == "" {
		return nil, fmt.Errorf("server returned an invalid account")
	}

	u.CacheUserBack(response.User)
	if err := u.SetThisUser(response.User.Username); err != nil {
		return nil, err
	}
	u.LoadLocalPfp(response.User.Username)

	return decoder, nil
}

func HandleServerCommunication(conn net.Conn, decoder *json.Decoder, gui *gui.GUI, c *chat.ChatCache, u *user.UserCache, opt *options.Options, connDone chan bool) {
	defer conn.Close()

	done := make(chan struct{})
	var once sync.Once
	signalDone := func() { once.Do(func() { close(done) }) }

	go serverRecieve(decoder, gui, c, u, opt, signalDone)
	go serverSend(conn, gui, done, signalDone)

	<-done
	connDone <- true
}

func CreateChatRequest(chatID int, reqType prot.RequestWhat, username string, messageContent string, messageID int) []byte {
	req := prot.ChatRequest{ChatID: chatID, Type: reqType, Username: username, MessageContent: messageContent, MessageID: messageID}
	bytes, err := json.Marshal(req)
	if err != nil {
		log.Error.Printf("Failed to marshal chat request: %s\n", err)
		return nil
	}
	return append(bytes, '\n')
}
