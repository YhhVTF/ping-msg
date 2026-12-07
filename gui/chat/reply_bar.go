package schat

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/YhhVTF/ping-msg/chat"
	"github.com/YhhVTF/ping-msg/log"
)

const replyPreviewMaxRunes = 100

func (g *ScreenChat) RefreshReplyBar(ch *chat.Chat) {
	g.Containers.ReplyBar.RemoveAll()

	for _, msgID := range ch.Selections.ReplyingTo {
		g.Containers.ReplyBar.Add(g.createReplyBarRow(ch, msgID))
	}
	g.Containers.ReplyBar.Refresh()
}

func (g *ScreenChat) createReplyBarRow(ch *chat.Chat, msgID int) fyne.CanvasObject {
	sender, preview := "?", g.opt.GUIText.Greeting.PlaceholderUnloaded
	if msg, exists := ch.Messages[msgID]; exists {
		sender = *msg.Username
		preview = replyPreview(msg.Content)
	}

	title := widget.NewLabel(fmt.Sprintf(g.opt.GUIText.ReplyBar.ReplyingTo, sender))
	title.TextStyle.Bold = true

	text := widget.NewLabel(preview)
	text.Truncation = fyne.TextTruncateEllipsis

	cancel := widget.NewButtonWithIcon("", theme.CancelIcon(), func() {
		ch.Selections.ReplyingTo = slices.DeleteFunc(
			ch.Selections.ReplyingTo, func(id int) bool { return id == msgID },
		)
		g.RefreshReplyBar(ch)
		g.Window.Canvas().Focus(g.Widgets.EntryMessage)
	})
	cancel.Importance = widget.LowImportance

	left := container.NewHBox(widget.NewIcon(theme.MailReplyIcon()), title)
	return container.NewBorder(nil, nil, left, cancel, text)
}

func replyPreview(content string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(content), "\n")
	if utf8.RuneCountInString(line) > replyPreviewMaxRunes {
		line = string([]rune(line)[:replyPreviewMaxRunes]) + "..."
	}
	return line
}

func (g *ScreenChat) ScrollToMessage(ch *chat.Chat, msgID int) bool {
	if len(ch.Islands) == 0 {
		return false
	}

	index := slices.Index(ch.Islands[ch.RenderedIsland].MessageIDs, msgID)
	if index < 0 {
		log.Info.Printf("Message %d isnt loaded, cant scroll to it\n", msgID)
		return false
	}

	ch.Selections.GeneralSelection = msgID
	g.Widgets.MessagesList.ScrollTo(index)
	g.Widgets.MessagesList.Select(index)
	g.Widgets.MessagesList.Refresh()
	return true
}