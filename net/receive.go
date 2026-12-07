package net

import (
	"errors"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"

	"encoding/json"
	"slices"

	"github.com/YhhVTF/ping-msg/chat"
	"github.com/YhhVTF/ping-msg/gui"
	"github.com/YhhVTF/ping-msg/log"
	options "github.com/YhhVTF/ping-msg/opt"
	prot "github.com/YhhVTF/ping-msg/protocol"
	"github.com/YhhVTF/ping-msg/user"
)

func handleChatMDResponse(resp *prot.ChatMetadataResponse, gui *gui.GUI, c *chat.ChatCache, u *user.UserCache) {
	switch resp.Type {
	case prot.ChatMetadataRequestCreate:
		c.Chats[resp.ChatID[0]] = chat.NewChat(&resp.Metadata[0])
		u.ThisUser.MemberOf = append(u.ThisUser.MemberOf, resp.ChatID[0])

		fyne.Do(func() { gui.Sidebar.ChatMetadataRespCreate(u) })

	case prot.ChatMetadataRequestGet:
		for _, chatMD := range resp.Metadata {
			c.Chats[chatMD.ID] = chat.NewChat(&chatMD)
		}
		fyne.Do(func() { gui.Sidebar.Widgets.ChatsList.Refresh() })

	case prot.ChatMetadataRequestJoin:
		c.Chats[resp.ChatID[0]] = chat.NewChat(&resp.Metadata[0])
		u.ThisUser.MemberOf = append(u.ThisUser.MemberOf, resp.ChatID[0])

		fyne.Do(func() { gui.Sidebar.ChatMetadataRespJoin(u) })

	case prot.ChatMetadataRequestLeave:
		delete(c.Chats, resp.ChatID[0])
		i := slices.Index(u.ThisUser.MemberOf, resp.ChatID[0])
		u.ThisUser.MemberOf = slices.Delete(u.ThisUser.MemberOf, i, i+1)

		fyne.Do(func() { gui.Sidebar.Widgets.ChatsList.Refresh() })
	}
}

func handleChatResponse(
	resp *prot.ChatResponse, gui *gui.GUI, c *chat.ChatCache, u *user.UserCache, opt *options.Options,
) {
	ch, joined := c.Chats[resp.ChatID]
	if !joined {
		return
	}
	if gui.Chat == nil {
		for _, m := range resp.Messages {
			ch.Metadata.LastMessageID = max(ch.Metadata.LastMessageID, m.ID)
		}
		return
	}

	switch resp.Type {
	case prot.ChatRequestAdd:
		u.CacheUserFront(resp.Users)
		requestPfps(gui, u, resp.Users)
		fyne.Do(func() { gui.Chat.RespAdd(resp, c, u, opt) })
	case prot.ChatRequestGet:
		var senders []string
		for _, m := range resp.Messages {
			if m.Username != "" {
				senders = append(senders, m.Username)
			}
		}
		u.CacheUserFront(senders)
		requestPfps(gui, u, senders)
		fyne.Do(func() { gui.Chat.RespGet(resp, c, u) })
	case prot.ChatRequestDelete:
		fyne.Do(func() { gui.Chat.RespDel(resp, c, opt) })
	case prot.ChatRequestEdit:
		fyne.Do(func() { gui.Chat.RespEdit(resp, c, u) })
	}
}

func serverRecieve(
	decoder *json.Decoder, gui *gui.GUI, c *chat.ChatCache, u *user.UserCache,
	opt *options.Options, signalDone func(),
) {
	for {
		var raw json.RawMessage
		if err := decoder.Decode(&raw); err != nil {
			signalDone()
			return
		}

		var chatResp prot.ChatResponse
		if err := json.Unmarshal(raw, &chatResp); err == nil && chatResp.Type != "" {
			log.Info.Printf("Received %s from server\n", chatResp.Type)

			if chatResp.Error != prot.NO_ERR {
				log.Error.Printf("Server returned error: %s\n", chatResp.Error)
				continue
			}
			handleChatResponse(&chatResp, gui, c, u, opt)
		}
		var userResp prot.UserResponse
		if err := json.Unmarshal(raw, &userResp); err == nil && userResp.Type != "" {
			log.Info.Printf("Received %s from server\n", userResp.Type)

			if userResp.Error != prot.NO_ERR {
				log.Error.Printf("Server returned error: %s\n", chatResp.Error)
				continue
			}
		}
		var chatMDResp prot.ChatMetadataResponse
		if err := json.Unmarshal(raw, &chatMDResp); err == nil && chatMDResp.Type != "" {
			log.Info.Printf("Received %s from server\n", chatMDResp.Type)

			if chatMDResp.Error != prot.NO_ERR {
				log.Error.Printf("Server returned error: %s\n", chatResp.Error)
				continue
			}
			handleChatMDResponse(&chatMDResp, gui, c, u)
		}
		var pfpResp prot.PfpResponse
		if err := json.Unmarshal(raw, &pfpResp); err == nil && pfpResp.Type != "" {
			log.Info.Printf("Received %s from server\n", pfpResp.Type)

			if pfpResp.Error != prot.NO_ERR {
				log.Error.Printf("Server returned error: %s\n", pfpResp.Error)

				if pfpResp.Type == prot.PfpRequestSet || pfpResp.Type == prot.PfpRequestRemove {
					fyne.Do(func() {
						dialog.ShowError(
							errors.New(opt.GUIText.OptionCardProfile.Errors.Rejected), gui.Window,
						)
					})
				}
				continue
			}
			handlePfpResponse(&pfpResp, gui, u)
		}
	}
}
