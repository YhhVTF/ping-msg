package sopt

import (
	"errors"
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"

	"github.com/YhhVTF/ping-msg/gui/avatar"
	"github.com/YhhVTF/ping-msg/log"
	options "github.com/YhhVTF/ping-msg/opt"
	"github.com/YhhVTF/ping-msg/pfp"
	prot "github.com/YhhVTF/ping-msg/protocol"
	"github.com/YhhVTF/ping-msg/user"
)

func pfpErrorText(err error, opt *options.Options) string {
	text := opt.GUIText.OptionCardProfile.Errors

	switch {
	case errors.Is(err, pfp.ErrTooLarge):
		return fmt.Sprintf(text.TooLarge, pfp.MaxFileBytes>>20)
	case errors.Is(err, pfp.ErrDimensions):
		return text.Dimensions
	case errors.Is(err, pfp.ErrUnsupported):
		return text.Unsupported
	default:
		return text.Save
	}
}

func createProfileCard(w fyne.Window, opt *options.Options, u *user.UserCache, sendPfp func(prot.PfpRequest) bool) (*widget.Card, func()) {
	text := opt.GUIText.OptionCardProfile

	username := ""
	if u.ThisUser != nil {
		username = u.ThisUser.Username
	}

	preview := avatar.New(96)
	refresh := func() {
		preview.SetUser(username, u.PfpOf(username))
	}
	refresh()

	showText := func(message string) {
		dialog.ShowError(errors.New(message), w)
	}
	showError := func(err error) {
		showText(pfpErrorText(err, opt))
	}

	send := func(req prot.PfpRequest) {
		if !sendPfp(req) {
			showText(text.Errors.Offline)
		}
	}

	buttonChange := widget.NewButton(text.ButtonChange.Label, func() {
		picker := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil {
				log.Error.Printf("Failed to open picture: %s\n", err)
				showError(err)
				return
			}

			if reader == nil {
				return
			}

			go func() {
				defer reader.Close()

				data, err := pfp.Process(reader)
				fyne.Do(func() {
					if err != nil {
						log.Error.Printf("Failed to process picture: %s\n", err)
						showError(err)
						return
					}
					send(prot.PfpRequest{Type: prot.PfpRequestSet, Data: data})
				})
			}()
		}, w)
		picker.SetFilter(storage.NewExtensionFileFilter(
			[]string{".png", ".jpg", ".jpeg", ".gif", ".webp"},
		))
		picker.Show()
	})

	buttonRemove := widget.NewButton(text.ButtonRemove.Label, func() {
		send(prot.PfpRequest{Type: prot.PfpRequestRemove})
	})

	if username == "" {
		buttonChange.Disable()
		buttonRemove.Disable()
	}

	content := container.NewVBox(
		container.NewCenter(preview),
		container.NewGridWithColumns(2, buttonChange, buttonRemove),
	)
	return widget.NewCard(text.CardTitle, text.CardSubtitle, content), refresh
}
