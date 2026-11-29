package dialogs

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/YhhVTF/ping-msg/log"
	options "github.com/YhhVTF/ping-msg/opt"
	prot "github.com/YhhVTF/ping-msg/protocol"
	"github.com/YhhVTF/ping-msg/user"
)

type DialogLogin struct {
	ButtonCreate *widget.Button
	ButtonLogin  *widget.Button
	Dialog       *dialog.CustomDialog
	Title        string
	ContentBase  *fyne.Container
	Prompt       *widget.Label
	Username     *widget.Entry
	Password     *widget.Entry
}

func InitDialogLogin(
	w fyne.Window,
	u *user.UserCache,
	opt *options.Options,
	loginError string,
) *DialogLogin {
	log.Info.Printf("Creating Dialog Login\n")

	d := &DialogLogin{}

	// Text telling the user what to do
	prompt := opt.GUIText.DialogLogin.Prompt
	if loginError != "" {
		prompt = loginError
	}
	d.Prompt = widget.NewLabel(prompt)

	d.Username = widget.NewEntry()
	d.Username.SetPlaceHolder(opt.GUIText.EntryUsername.Label)

	d.Password = widget.NewPasswordEntry()
	d.Password.SetPlaceHolder("Password")

	// add them to a new vbox
	d.ContentBase = container.NewVBox(d.Prompt, d.Username, d.Password)

	submit := func(authType prot.RequestWhat) {
		username := strings.TrimSpace(d.Username.Text)
		password := d.Password.Text

		if username == "" {
			d.Prompt.SetText("Enter a username.")
			return
		}
		if len(username) < 3 || len(username) > 32 {
			d.Prompt.SetText("Username must be 3-32 characters.")
			return
		}
		if len(password) < 8 || len(password) > 128 {
			d.Prompt.SetText("Password must be 8-128 characters.")
			return
		}

		u.BeginAuthentication(authType, username, password)

		d.Dialog.Dismiss()
		d.Dialog.Hide()
		d.Dialog = nil
	}

	d.ButtonLogin = widget.NewButton(opt.GUIText.DialogLogin.Title, func() {
		submit(prot.UserRequestLogin)
	})

	d.ButtonCreate = widget.NewButton("Create account", func() {
		submit(prot.UserRequestCreateAccount)
	})

	d.Dialog = dialog.NewCustom(
		opt.GUIText.DialogLogin.Title,
		"",
		d.ContentBase,
		w,
	)
	d.Dialog.SetButtons([]fyne.CanvasObject{
		d.ButtonLogin,
		d.ButtonCreate,
	})

	d.Dialog.Resize(fyne.NewSize(
		opt.GUI.DialogConnIssues.Size[0],
		opt.GUI.DialogConnIssues.Size[1],
	))
	d.Dialog.Show()

	d.Username.OnSubmitted = func(string) {
		w.Canvas().Focus(d.Password)
	}
	d.Password.OnSubmitted = func(string) {
		submit(prot.UserRequestLogin)
	}

	return d
}
