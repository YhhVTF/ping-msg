package schat

import (
	"github.com/YhhVTF/ping-msg/chat"
	ping "github.com/YhhVTF/ping-msg/global"
	prot "github.com/YhhVTF/ping-msg/protocol"
	"github.com/YhhVTF/ping-msg/user"
)

func (g *ScreenChat) ChatRequestAdd(msgContent string, c *chat.ChatCache, u *user.UserCache) {
	g.OutgoingReqChat <- prot.ChatRequest{
		ChatID:         c.ThisChat.Metadata.ID,
		MessageContent: msgContent,
		MessageID:      prot.NO_ID,
		RepliedIDs:     c.ThisChat.Selections.ReplyingTo,
		Type:           prot.ChatRequestAdd,
		Username:       u.ThisUser.Username,
	}
}

func (g *ScreenChat) ChatRequestDelete(msgID int, c *chat.ChatCache, u *user.UserCache) {
	g.OutgoingReqChat <- prot.ChatRequest{
		ChatID:    c.ThisChat.Metadata.ID,
		MessageID: msgID,
		Type:      prot.ChatRequestDelete,
		Username:  u.ThisUser.Username,
	}
}

func (g *ScreenChat) ChatRequestEdit(msgID int, msgContent string, c *chat.ChatCache, u *user.UserCache) {
	g.OutgoingReqChat <- prot.ChatRequest{
		ChatID:         c.ThisChat.Metadata.ID,
		MessageContent: msgContent,
		MessageID:      msgID,
		Type:           prot.ChatRequestEdit,
		Username:       u.ThisUser.Username,
	}
}

func (g *ScreenChat) ChatRequestGet(msgID int, c *chat.ChatCache, u *user.UserCache) {
	g.OutgoingReqChat <- prot.ChatRequest{
		ChatID:    c.ThisChat.Metadata.ID,
		MessageID: msgID,
		Type:      prot.ChatRequestGet,
		Username:  u.ThisUser.Username,
	}
}

func (g *ScreenChat) RequestHistory(c *chat.ChatCache, u *user.UserCache) {
	ch := c.ThisChat
	if ch.HistoryRequested || !ping.Connected {
		return
	}

	target := ch.Metadata.LastMessageID
	if len(ch.Islands) > 0 {
		target = ch.Islands[0].EarlierBound - 1
	}
	if target < 0 {
		return
	}

	ch.HistoryRequested = true
	g.ChatRequestGet(target, c, u)
}
