package schat

import (
	"github.com/YhhVTF/ping-msg/audio"
	"github.com/YhhVTF/ping-msg/chat"
	"github.com/YhhVTF/ping-msg/log"
	options "github.com/YhhVTF/ping-msg/opt"
	prot "github.com/YhhVTF/ping-msg/protocol"
	"github.com/YhhVTF/ping-msg/user"
)

func (g *ScreenChat) RespAdd(
	resp *prot.ChatResponse, c *chat.ChatCache, u *user.UserCache, opt *options.Options,
) {
	chat := c.Chats[resp.ChatID]

	err := chat.CacheMessages(resp.Messages, u)
	if err != nil {
		log.Error.Printf("Failed to cache messages: %s\n", err)
		return
	}

	if c.ThisChat != nil && c.ThisChat.Metadata.ID == resp.ChatID {
		g.Widgets.MessagesList.Refresh()
		g.Widgets.MessagesList.ScrollToBottom()
	}

	for _, msgRaw := range resp.Messages {
		if msgRaw.Username != u.ThisUser.Username {
			audio.PlaySound("msgin.wav")
			break
		} else if msgRaw.Username == u.ThisUser.Username {
			audio.PlaySound("msgout.wav")
		}
	}
}

func (g *ScreenChat) RespDel(resp *prot.ChatResponse, c *chat.ChatCache, opt *options.Options) {
	//// Delete corresponding message widget if it exists
	//if msgWidget, exists := g.Widgets.Messages[resp.MessageID]; exists &&
	//	resp.ChatID == c.ThisChat.Metadata.ID {
	//	// Replace replied message widget text using ParseMarkdown and Refresh
	//	if repliedMsg, exists := g.Widgets.RepliedMessages[resp.MessageID]; exists {
	//		repliedMsg.UsernameLbl.SetText("")
	//		repliedMsg.Text.ParseMarkdown(opt.GUIText.Greeting.PlaceholderDeleted)
	//		repliedMsg.Text.Refresh()
	//	}
	//	// Deallocate message widget
	//	msgWidget.Base.Hide()
	//	delete(g.Widgets.Messages, resp.MessageID)
	//	g.Containers.Chat.VScroll.Refresh()
	//}
	log.Info.Printf("Updating message %d cache (%s)\n", resp.MessageID, resp.Type)
	// Delete message in cache
	chat := c.Chats[resp.ChatID]
	delete(chat.MessagesBind, resp.MessageID)
	delete(chat.Messages, resp.MessageID)

	if c.ThisChat != nil && c.ThisChat.Metadata.ID == resp.ChatID {
		g.Widgets.MessagesList.Refresh()
	}
}

func (g *ScreenChat) RespEdit(resp *prot.ChatResponse, c *chat.ChatCache, u *user.UserCache) {
	log.Info.Printf("Updating message %d cache (%s)\n", resp.MessageID, resp.Type)
	// Edit message in cache
	chat := c.Chats[resp.ChatID]
	msg, exists := chat.Messages[resp.MessageID]
	if !exists {
		return
	}
	msg.Content = resp.Messages[0].Content
	chat.MessagesBind[resp.MessageID].Set(resp.Messages[0].Content)

	if c.ThisChat != nil && c.ThisChat.Metadata.ID == resp.ChatID {
		g.Widgets.MessagesList.Refresh()
	}
}

func (g *ScreenChat) RespGet(resp *prot.ChatResponse, c *chat.ChatCache, u *user.UserCache) {
	ch, exists := c.Chats[resp.ChatID]
	if !exists {
		return
	}

	//skip messages alr loaded
	msgs := make([]prot.MessageRaw, 0, len(resp.Messages))
	for _, m := range resp.Messages {
		if !ch.IsLoaded(m.ID) {
			msgs = append(msgs, m)
		}
	}
	if len(msgs) == 0 {
		return
	}

	if err := ch.CacheMessages(msgs, u); err != nil {
		log.Error.Printf("Failed to cache messages: %s\n", err)
		return
	}

	if c.ThisChat != nil && c.ThisChat.Metadata.ID == resp.ChatID {
		g.Widgets.MessagesList.Refresh()
		g.Widgets.MessagesList.ScrollToBottom()
	}
}
