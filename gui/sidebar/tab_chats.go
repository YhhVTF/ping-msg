package sside

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"fmt"

	"github.com/YhhVTF/ping-msg/chat"
	"github.com/YhhVTF/ping-msg/gui/screen"
	"github.com/YhhVTF/ping-msg/user"
)

// Chat card - A card with information about a chat. It will open said chat in the chat screen upon being clicked

func createChatCardTemplate() *widget.Card {
    c := container.NewVBox(widget.NewLabel(""), widget.NewButton("->", func(){}))
    return widget.NewCard("", "", c)
}

func joinedChatIDs(c *chat.ChatCache, u *user.UserCache) []int {
    ids := make([]int, 0, len(u.ThisUser.MemberOf))
    for _, id := range u.ThisUser.MemberOf {
        if _, exists := c.Chats[id]; exists {
            ids = append(ids, id)
        }
    }
    return ids
}

func (g *ScreenSidebar) InitChatsList(c *chat.ChatCache, u *user.UserCache) {
    g.Widgets.ChatsList = widget.NewList(
        func() int {
            return len(joinedChatIDs(c, u))
        },
        func() fyne.CanvasObject {
            return createChatCardTemplate()
        },
        func(i widget.ListItemID, o fyne.CanvasObject) {
            ids := joinedChatIDs(c, u)
            if i >= len(ids) {
                return
            }
            chatCache, exists := c.Chats[ids[i]]
            if !exists {
                return
            }
            updateChatCard(o.(*widget.Card), chatCache, c, g.ScreenManager)
        },
    )
    g.Base.Items[1].Content.(*fyne.Container).Add(g.Widgets.ChatsList)
}

func updateChatCard(
    chatCard *widget.Card, chatCache *chat.Chat,
    c *chat.ChatCache, s *screen.ScreenManager,
) {
    chatCard.Content.(*fyne.Container).Objects[0].(*widget.Label).SetText(
        fmt.Sprintf("%d", chatCache.Metadata.ID),
    )
    chatCard.Content.(*fyne.Container).Objects[1].(*widget.Button).OnTapped = func() {
        defer s.ScreenChatFocusDefault()

        if c.ThisChat == nil {
            c.ThisChat = chatCache
            s.ScreenChatFull()
            return
        }
        if chatCache.Metadata.ID == c.ThisChat.Metadata.ID { return }
        c.ThisChat = chatCache
        s.ScreenChatFull()
    }
}
